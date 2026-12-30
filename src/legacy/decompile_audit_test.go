package legacy

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"sort"
	"strconv"
	"strings"
	"testing"
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/internal/alloc"
	"github.com/opennox/opennox/v1/server"
)

func isMathCall(ce *ast.CallExpr, fn string) bool {
	sel, ok := ce.Fun.(*ast.SelectorExpr)
	if !ok {
		return false
	}
	id, ok := sel.X.(*ast.Ident)
	return ok && id.Name == "math" && sel.Sel.Name == fn
}

func exprMentionsField(n ast.Node, fields ...string) bool {
	found := false
	ast.Inspect(n, func(x ast.Node) bool {
		if found {
			return false
		}
		if sel, ok := x.(*ast.SelectorExpr); ok {
			for _, f := range fields {
				if sel.Sel.Name == f {
					found = true
					return false
				}
			}
		}
		return true
	})
	return found
}

func unwrapCast(e ast.Expr) (string, ast.Expr, bool) {
	ce, ok := e.(*ast.CallExpr)
	if !ok || len(ce.Args) != 1 {
		return "", nil, false
	}
	if id, ok := ce.Fun.(*ast.Ident); ok {
		return id.Name, ce.Args[0], true
	}
	return "", nil, false
}

func unwrapParenExpr(e ast.Expr) ast.Expr {
	for {
		p, ok := e.(*ast.ParenExpr)
		if !ok {
			return e
		}
		e = p.X
	}
}

func parseAuditIntLit(e ast.Expr) (int64, bool) {
	switch v := unwrapParenExpr(e).(type) {
	case *ast.BasicLit:
		if v.Kind == token.INT {
			if n, err := strconv.ParseInt(v.Value, 0, 64); err == nil {
				return n, true
			}
		}
	}
	return 0, false
}

// TestNoFloatBitcastDecompileBugs statically audits all non-test Go files in
// package legacy for recurring IDA Hex-Rays float/int/pointer decompilation bugs:
//  1. Float32frombits applied to integer bitmask fields (ObjClass, ObjFlags, ObjSubClass).
//  2. Bitwise operations on integer casts of Float32frombits(...).
//  3. Pointer-punned float32 wrappers in *_funcs.go callback descriptor files.
//  4. Functions taking a float32 parameter and decoding it as a pointer via Float32bits.
//  5. Storing math.Float32bits(float32(intParam)) where intParam is an integer parameter.
func TestNoFloatBitcastDecompileBugs(t *testing.T) {
	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatalf("read dir: %v", err)
	}
	var goFiles []string
	for _, e := range entries {
		name := e.Name()
		if !e.IsDir() && strings.HasSuffix(name, ".go") && !strings.HasSuffix(name, "_test.go") && !strings.HasPrefix(name, "ctest_") && name != "ctest.go" {
			goFiles = append(goFiles, name)
		}
	}
	sort.Strings(goFiles)

	intTypes := map[string]bool{
		"int": true, "int8": true, "int16": true, "int32": true, "int64": true,
		"uint": true, "uint8": true, "uint16": true, "uint32": true, "uint64": true,
		"byte": true, "uintptr": true,
	}

	fset := token.NewFileSet()
	var violations []string

	for _, name := range goFiles {
		f, err := parser.ParseFile(fset, name, nil, 0)
		if err != nil {
			t.Fatalf("parse %s: %v", name, err)
		}

		// Rule 3: callback descriptor wrapper files must not use math.Float32frombits to pass pointers through float32.
		if strings.HasSuffix(name, "_funcs.go") {
			ast.Inspect(f, func(n ast.Node) bool {
				if ce, ok := n.(*ast.CallExpr); ok && isMathCall(ce, "Float32frombits") {
					violations = append(violations, fset.Position(ce.Pos()).String()+": "+name+" must not pass pointers through float32 via math.Float32frombits")
				}
				return true
			})
		}

		for _, decl := range f.Decls {
			fd, ok := decl.(*ast.FuncDecl)
			if !ok || fd.Body == nil {
				continue
			}

			// Collect float32 and integer parameter names for Rules 4 & 5.
			floatParams := make(map[string]bool)
			intParams := make(map[string]bool)
			if fd.Type.Params != nil {
				for _, field := range fd.Type.Params.List {
					tid, ok := field.Type.(*ast.Ident)
					if !ok {
						continue
					}
					for _, p := range field.Names {
						if tid.Name == "float32" {
							floatParams[p.Name] = true
						} else if intTypes[tid.Name] {
							intParams[p.Name] = true
						}
					}
				}
			}

			ast.Inspect(fd.Body, func(n ast.Node) bool {
				switch node := n.(type) {
				case *ast.CallExpr:
					// Rule 1: math.Float32frombits on ObjClass/ObjFlags/ObjSubClass.
					if isMathCall(node, "Float32frombits") && len(node.Args) == 1 {
						if exprMentionsField(node.Args[0], "ObjClass", "ObjFlags", "ObjSubClass") {
							violations = append(violations, fset.Position(node.Pos()).String()+": math.Float32frombits applied to integer bitmask field (ObjClass/ObjFlags/ObjSubClass)")
						}
					}

					// Rule 4: pointer conversion of math.Float32bits(floatParam) via u32Ptr, intPtr, or unsafe.Pointer(...).
					isPtrConv := false
					if fnId, ok := node.Fun.(*ast.Ident); ok && (fnId.Name == "u32Ptr" || fnId.Name == "intPtr") && len(node.Args) == 1 {
						isPtrConv = true
					} else if sel, ok := node.Fun.(*ast.SelectorExpr); ok && len(node.Args) == 1 {
						if xid, ok := sel.X.(*ast.Ident); ok && xid.Name == "unsafe" && sel.Sel.Name == "Pointer" {
							isPtrConv = true
						}
					}
					if isPtrConv {
						ast.Inspect(node.Args[0], func(inner ast.Node) bool {
							if ce, ok := inner.(*ast.CallExpr); ok && isMathCall(ce, "Float32bits") && len(ce.Args) == 1 {
								arg := ce.Args[0]
								if _, unwrapped, ok := unwrapCast(arg); ok {
									arg = unwrapped
								}
								if id, ok := arg.(*ast.Ident); ok && floatParams[id.Name] {
									violations = append(violations, fset.Position(node.Pos()).String()+": pointer decoded from float32 parameter "+id.Name+" via math.Float32bits; change parameter to unsafe.Pointer")
								}
							}
							return true
						})
					}

				case *ast.BinaryExpr:
					// Rule 2: bitwise op on int-cast of math.Float32frombits(...).
					switch node.Op {
					case token.AND, token.OR, token.XOR, token.AND_NOT, token.SHL, token.SHR:
						for _, side := range []ast.Expr{node.X, node.Y} {
							cur := side
							sawIntCast := false
							for {
								tname, inner, ok := unwrapCast(cur)
								if !ok {
									break
								}
								if intTypes[tname] {
									sawIntCast = true
								}
								cur = inner
							}
							if sawIntCast {
								if ce, ok := cur.(*ast.CallExpr); ok && isMathCall(ce, "Float32frombits") {
									violations = append(violations, fset.Position(node.Pos()).String()+": bitwise operator "+node.Op.String()+" applied to integer cast of math.Float32frombits(...)")
								}
							}
						}
					case token.EQL, token.NEQ:
						// Rule 6: impossible bitmask comparison (x & M) == V where (V &^ M) != 0.
						var andExpr *ast.BinaryExpr
						var val int64
						var hasVal bool
						if b, ok := unwrapParenExpr(node.X).(*ast.BinaryExpr); ok && b.Op == token.AND {
							andExpr = b
							val, hasVal = parseAuditIntLit(node.Y)
						} else if b, ok := unwrapParenExpr(node.Y).(*ast.BinaryExpr); ok && b.Op == token.AND {
							andExpr = b
							val, hasVal = parseAuditIntLit(node.X)
						}
						if andExpr != nil && hasVal && val > 0 {
							mask, ok1 := parseAuditIntLit(andExpr.Y)
							if !ok1 {
								mask, ok1 = parseAuditIntLit(andExpr.X)
							}
							if ok1 && mask >= 0 && (val&^mask) != 0 {
								violations = append(violations, fset.Position(node.Pos()).String()+": impossible bitmask comparison (value has bits outside mask)")
							}
						}
					}
					// Rule 7: widening uint8/byte/uint16 then masking exclusively above its bit width.
					if node.Op == token.AND {
						checkNarrow := func(lhs, rhs ast.Expr) {
							mask, ok := parseAuditIntLit(rhs)
							if !ok || mask <= 0 {
								return
							}
							if _, inner1, ok := unwrapCast(unwrapParenExpr(lhs)); ok {
								if t2, _, ok := unwrapCast(unwrapParenExpr(inner1)); ok {
									if (t2 == "uint8" || t2 == "byte") && (mask&^0xFF) != 0 && (mask&0xFF) == 0 {
										violations = append(violations, fset.Position(node.Pos()).String()+": high bitmask applied to widened "+t2+" (always 0)")
									}
									if t2 == "uint16" && (mask&^0xFFFF) != 0 && (mask&0xFFFF) == 0 {
										violations = append(violations, fset.Position(node.Pos()).String()+": high bitmask applied to widened uint16 (always 0)")
									}
								}
							}
						}
						checkNarrow(node.X, node.Y)
						checkNarrow(node.Y, node.X)
					}

				case *ast.AssignStmt:
					// Rule 5: assigning math.Float32bits(float32(intParam)) into a struct field.
					for i, rhs := range node.Rhs {
						if i >= len(node.Lhs) {
							break
						}
						if _, ok := node.Lhs[i].(*ast.SelectorExpr); !ok {
							continue
						}
						ce, ok := rhs.(*ast.CallExpr)
						if !ok || !isMathCall(ce, "Float32bits") || len(ce.Args) != 1 {
							continue
						}
						tname, inner, ok := unwrapCast(ce.Args[0])
						if !ok || tname != "float32" {
							continue
						}
						if id, ok := inner.(*ast.Ident); ok && intParams[id.Name] {
							violations = append(violations, fset.Position(rhs.Pos()).String()+": struct field assigned math.Float32bits(float32("+id.Name+")) from integer parameter; likely Hex-Rays float-punned int bug")
						}
					}
				}
				return true
			})
		}
	}

	if len(violations) > 0 {
		t.Fatalf("found %d float-bitcast decompilation bug(s):\n%s", len(violations), strings.Join(violations, "\n"))
	}
}

// TestFixedFloatBitmaskBehaviors directly validates that the fixed functions
// honor real ObjClass / ObjFlags bitmasks instead of converting bit patterns
// through float32 (which previously evaluated them to 0).
func TestFixedFloatBitmaskBehaviors(t *testing.T) {
	// 1. Pentagram teleport (sub_53C140): ObjClass & 0x420000 must block teleportation.
	{
		obj, freeObj := alloc.New(server.Object{})
		defer freeObj()
		obj.PosVec.X, obj.PosVec.Y = 100, 200
		obj.ObjClass = object.Class(0x20000) // excluded by 0x420000 mask
		dst := [2]float32{999, 888}
		sub_53C140((*float32)(unsafe.Pointer(obj)), int32(uintptr(unsafe.Pointer(&dst[0]))))
		if obj.PosVec.X != 100 || obj.PosVec.Y != 200 {
			t.Fatalf("sub_53C140 teleported excluded class 0x20000 to (%v,%v)", obj.PosVec.X, obj.PosVec.Y)
		}
	}

	// 2. sub_4EB340: ObjFlags & 0x8020 must exclude dead/destroyed objects, while
	//    ObjClass & 0x20006 must allow live monsters/players.
	{
		origBest := *memmap.PtrFloat32(0x5D4594, 1567836)
		origPtr := dword_5d4594_1567928
		origExcl1 := memmap.Uint32(0x5D4594, 1567840)
		origExcl2 := memmap.Uint32(0x5D4594, 1567932)
		origCheck := memmap.Int32(0x5D4594, 1567924)
		defer func() {
			*memmap.PtrFloat32(0x5D4594, 1567836) = origBest
			dword_5d4594_1567928 = origPtr
			*memmap.PtrUint32(0x5D4594, 1567840) = origExcl1
			*memmap.PtrUint32(0x5D4594, 1567932) = origExcl2
			*memmap.PtrInt32(0x5D4594, 1567924) = origCheck
		}()

		*memmap.PtrUint32(0x5D4594, 1567840) = 0
		*memmap.PtrUint32(0x5D4594, 1567932) = 0
		*memmap.PtrInt32(0x5D4594, 1567924) = 0
		*memmap.PtrFloat32(0x5D4594, 1567836) = 999999
		dword_5d4594_1567928 = 0

		obj, freeObj := alloc.New(server.Object{})
		defer freeObj()
		obj.ObjClass = object.ClassMonster // 0x2
		obj.ObjFlags = object.FlagDead     // 0x8000 -> must be excluded
		pt := [2]float32{0, 0}
		sub_4EB340((*float32)(unsafe.Pointer(obj)), (*types.Pointf)(unsafe.Pointer(&pt[0])))
		if dword_5d4594_1567928 != 0 {
			t.Fatalf("sub_4EB340 selected dead monster (ObjFlags=0x8000)")
		}
	}
}
