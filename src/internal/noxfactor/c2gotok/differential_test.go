package c2gotok

import (
	"bytes"
	"go/token"
	"testing"

	"github.com/stretchr/testify/require"
)

type badMatchOp struct {
	res matchRes
}

func (b badMatchOp) Matches(Token) bool {
	return true
}

func (b badMatchOp) Result() ([]Token, matchRes) {
	return nil, b.res
}

func TestDifferentialTokenizeAndPrint(t *testing.T) {
	cases := []struct {
		name string
		src  string
	}{
		{name: "empty", src: ""},
		{name: "spaces_only", src: "   \t\n  "},
		{name: "leading_and_trailing_space", src: "  int x = 1;  \n"},
		{name: "auto_semi_before_comment", src: "int x // trailing comment\nint y /* block */ \n"},
		{name: "literals_keywords_ops", src: "if (a + 1.5 == 'c') return \"ok\";\n"},
		{name: "scanner_error_unterminated_string", src: "int x = \"unterminated\n"},
		{name: "preprocessor_illegal", src: "#define FOO 1\n"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			toks := Tokenize([]byte(tc.src))
			var buf bytes.Buffer
			Print(&buf, toks)
			require.Equal(t, tc.src, buf.String())
		})
	}
}

func TestDifferentialTokenMethods(t *testing.T) {
	require.Equal(t, "   ", (Token{Tok: token.ILLEGAL, Lit: "   "}).String())
	require.Equal(t, "// hi", (Token{Tok: token.COMMENT, Lit: "// hi"}).String())
	require.Equal(t, ";", (Token{Tok: token.SEMICOLON, Lit: ";"}).String())
	require.Equal(t, "", (Token{Tok: token.SEMICOLON, Lit: ""}).String())
	require.Equal(t, "+", (Token{Tok: token.ADD}).String())
	require.Equal(t, "if", (Token{Tok: token.IF, Lit: "if"}).String())
	require.Equal(t, "foo", (Token{Tok: token.IDENT, Lit: "foo"}).String())
	require.Equal(t, "42", (Token{Tok: token.INT, Lit: "42"}).String())
	require.Panics(t, func() {
		_ = (Token{Tok: token.EOF}).String()
	})

	require.True(t, (Token{Tok: token.ILLEGAL, Lit: " \t\n"}).IsSpace())
	require.False(t, (Token{Tok: token.ILLEGAL, Lit: "#"}).IsSpace())
	require.False(t, (Token{Tok: token.IDENT, Lit: " "}).IsSpace())
}

func TestDifferentialC2GoConversions(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want string
	}{
		{
			name: "empty",
			in:   "",
			want: "",
		},
		{
			name: "spaces_only",
			in:   "  \t\n",
			want: "  \t\n",
		},
		{
			name: "two_word_types",
			in:   "unsigned int a; unsigned short b; unsigned char c; const char d; unsigned long e;",
			want: "uint32 a; uint16 b; byte c; byte d; unsigned long e;",
		},
		{
			name: "ident_types_and_field_preservation",
			in:   "uint64_t a; uint32_t b; uint16_t c; uint8_t d; char e; short f; float g; double h; s.char = s.short;",
			want: "uint64 a; uint32 b; uint16 c; uint8 d; byte e; int16 f; float32 g; float64 h; s.char = s.short;",
		},
		{
			name: "literal_suffixes",
			in:   "x = 10u + 20 + 30x;",
			want: "x = 10 + 20 + 30x;",
		},
		{
			name: "field_access_and_sub",
			in:   "a->b = c - d;",
			want: "a.b = c - d;",
		},
		{
			name: "casts_scalar_ptr_addr",
			in:   "a = (int)x; b = (uint16_t* *)y; c = (uint32_t*)&z; d = (int)fn(x); e = (int)arr[0]; f = (int*)fn(); g = (int*)&fn();",
			want: "a = int(x); b = (**uint16)(y); c = (*uint32)(&z); d = (int)fn(x); e = (int)arr[0]; f = (*int)fn(); g = (*int)&fn();",
		},
		{
			name: "if_for_while_nested_parens",
			in:   "if ((a + b) == 1) {\n\tfor (i = 0; i < (n + 1); i++) {\n\t\twhile (1) {\n\t\t\twhile ((k > 0)) {\n\t\t\t\tk--;\n\t\t\t}\n\t\t}\n\t}\n}\n",
			want: "if (a + b) == 1 {\n\tfor i = 0; i < (n + 1); i++ {\n\t\tfor {\n\t\t\tfor k > 0 {\n\t\t\t\tk--;\n\t\t\t}\n\t\t}\n\t}\n}\n",
		},
		{
			name: "do_while_and_non_matching_do",
			in:   "do {\n\tx++;\n} while (x < 5u);\ndo_other();",
			want: "for {\n\t\tx++;\n\tif !(x < 5) {\n\t\t\tbreak\n\t\t}\n\t}\ndo_other();",
		},
		{
			name: "do_not_matching_block",
			in:   "do something;",
			want: "do something;",
		},
		{
			name: "short_input",
			in:   "x;",
			want: "x;",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			toks := Tokenize([]byte(tc.in))
			gotToks := C2Go(toks)
			var buf bytes.Buffer
			Print(&buf, gotToks)
			require.Equal(t, tc.want, buf.String())
		})
	}
}

func TestDifferentialC2GoInternals(t *testing.T) {
	t.Run("checkAssignConv", func(t *testing.T) {
		conv := &c2goConv{toks: Tokenize([]byte("= (**uint32_t)x;"))}
		toks, ok := conv.checkAssignConv()
		require.True(t, ok)
		require.Nil(t, toks)
		var buf bytes.Buffer
		Print(&buf, conv.toks)
		require.Equal(t, "=x;", buf.String())

		conv2 := &c2goConv{toks: Tokenize([]byte("= (int)y;"))}
		_, ok = conv2.checkAssignConv()
		require.True(t, ok)
		buf.Reset()
		Print(&buf, conv2.toks)
		require.Equal(t, "=y;", buf.String())

		conv3 := &c2goConv{toks: Tokenize([]byte("= (unknownType)z"))}
		_, ok = conv3.checkAssignConv()
		require.False(t, ok)
	})

	t.Run("skip_replace_spaces_skipSpaces", func(t *testing.T) {
		conv := &c2goConv{}
		// Empty spaces()
		i, ok := conv.spaces()
		require.Equal(t, 0, i)
		require.False(t, ok)

		// skip(0) no-op
		conv.toks = Tokenize([]byte("  abc"))
		conv.skip(0)
		require.Equal(t, token.Token(0), conv.prev.Tok)

		// skipSpaces when leading spaces exist and when none exist
		conv.skipSpaces()
		require.Equal(t, "abc", conv.toks[0].Lit)
		conv.skipSpaces()
		require.Equal(t, "abc", conv.toks[0].Lit)

		// replace with n == len(replace), n > len(replace), n < len(replace)
		conv.toks = []Token{{Tok: token.IDENT, Lit: "a"}, {Tok: token.IDENT, Lit: "b"}}
		conv.replace(1, Token{Tok: token.IDENT, Lit: "x"})
		require.Len(t, conv.toks, 2)
		require.Equal(t, "x", conv.toks[0].Lit)

		conv.replace(2, Token{Tok: token.IDENT, Lit: "y"})
		require.Len(t, conv.toks, 1)
		require.Equal(t, "y", conv.toks[0].Lit)

		conv.replace(1, Token{Tok: token.IDENT, Lit: "p"}, Token{Tok: token.IDENT, Lit: "q"})
		require.Len(t, conv.toks, 2)
		require.Equal(t, "p", conv.toks[0].Lit)
		require.Equal(t, "q", conv.toks[1].Lit)
	})

	t.Run("asMatchOp_mustMatchSpace_and_panics", func(t *testing.T) {
		conv := &c2goConv{toks: Tokenize([]byte("a b"))}

		// matchFunc branch
		mf := matchFunc(func(tk Token) bool { return tk.Lit == "a" })
		op := conv.asMatchOp(mf)
		require.True(t, op.Matches(Token{Tok: token.IDENT, Lit: "a"}))
		resToks, res := op.Result()
		require.Equal(t, matchDone, res)
		require.Len(t, resToks, 1)

		// matchTok fail Result()
		opFail := conv.asMatchOp(mf)
		require.False(t, opFail.Matches(Token{Tok: token.IDENT, Lit: "b"}))
		resToks, res = opFail.Result()
		require.Equal(t, matchFail, res)
		require.Nil(t, resToks)

		// asMatchOp invalid type panics
		require.Panics(t, func() {
			_ = conv.asMatchOp(12345)
		})

		// mustMatchSpace
		ms := conv.mustMatchSpace()
		require.True(t, ms.Matches(Token{Tok: token.ILLEGAL, Lit: " "}))
		resToks, res = ms.Result()
		require.Equal(t, matchMore, res)
		require.Nil(t, resToks)
		require.False(t, ms.Matches(Token{Tok: token.IDENT, Lit: "x"}))
		resToks, res = ms.Result()
		require.Equal(t, matchDone, res)
		require.Len(t, resToks, 1)

		msFail := conv.mustMatchSpace()
		require.False(t, msFail.Matches(Token{Tok: token.IDENT, Lit: "x"}))
		resToks, res = msFail.Result()
		require.Equal(t, matchFail, res)
		require.Nil(t, resToks)

		// tokens() panic on unexpected matchRes (matchNone)
		require.Panics(t, func() {
			_, _, _ = conv.tokens(true, badMatchOp{res: matchNone})
		})
	})

	t.Run("matchBraces_edge_cases", func(t *testing.T) {
		mb := &matchBraces{lb: token.LPAREN, rb: token.RPAREN}
		require.True(t, mb.Matches(Token{Tok: token.LPAREN}))
		require.Equal(t, 1, mb.lvl)
		toks, res := mb.Result()
		require.Nil(t, toks)
		require.Equal(t, matchMore, res)

		require.True(t, mb.Matches(Token{Tok: token.LPAREN}))
		require.Equal(t, 2, mb.lvl)
		require.True(t, mb.Matches(Token{Tok: token.RPAREN}))
		require.Equal(t, 1, mb.lvl)
		require.True(t, mb.Matches(Token{Tok: token.RPAREN}))
		require.Equal(t, 0, mb.lvl)
		require.True(t, mb.Matches(Token{Tok: token.RPAREN}))
		toks, res = mb.Result()
		require.Equal(t, matchDone, res)
		require.Len(t, toks, 5)

		// Defensive negative lvl guard
		mbNeg := &matchBraces{lb: token.LPAREN, rb: token.RPAREN, lvl: -1}
		require.False(t, mbNeg.Matches(Token{Tok: token.RPAREN}))
		toks, res = mbNeg.Result()
		require.Nil(t, toks)
		require.Equal(t, matchFail, res)
	})
}
