package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

const DeadWord = 0xacacacac

func nox_new_alloc_class(name *int8, size, cnt int) *nox_alloc_class {
	return (*nox_alloc_class)(alloc.NewClass(GoString(name), uintptr(size), cnt).UPtr())
}

func nox_new_alloc_class_dynamic(name *int8, size, cnt int) *nox_alloc_class {
	return (*nox_alloc_class)(alloc.NewDynamicClass(GoString(name), uintptr(size), cnt).UPtr())
}

func nox_free_alloc_class(p *nox_alloc_class) {
	alloc.AsClass(unsafe.Pointer(p)).Free()
}

func nox_alloc_class_new_obj_zero(p *nox_alloc_class) unsafe.Pointer {
	return alloc.AsClass(unsafe.Pointer(p)).NewObject()
}

func nox_alloc_class_free_obj_first(p *nox_alloc_class, obj unsafe.Pointer) {
	alloc.AsClass(unsafe.Pointer(p)).FreeObjectFirst(obj)
}

func nox_alloc_class_free_all(p *nox_alloc_class) {
	alloc.AsClass(unsafe.Pointer(p)).FreeAllObjects()
}
