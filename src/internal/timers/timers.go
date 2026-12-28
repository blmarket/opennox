package timers

const MaxID = 32000

type Args[T comparable] struct {
	Callback int    // identifier of a callback function
	Arg      uint32 // optional argument to the callback
	Trigger  T
	Caller   T
}

type entry[T comparable] struct {
	frame uint32
	id    uint32
	arg   Args[T]
	next  *entry[T]
	prev  *entry[T]
}

type Queue[T comparable] struct {
	lastID uint32
	head   *entry[T]
}

func (q *Queue[T]) nextID() uint32 {
	q.lastID++
	id := q.lastID
	if q.lastID > MaxID {
		id = 1
		q.lastID = 1
	}
	return id
}

func (q *Queue[T]) append(e *entry[T]) {
	var last *entry[T]
	for it := q.head; it != nil; it = it.next {
		last = it
	}
	if last != nil {
		last.next = e
		e.prev = last
	} else {
		q.head = e
		e.prev = nil
	}
}

func (q *Queue[T]) removeAndNext(e *entry[T]) *entry[T] {
	next := e.next
	if next != nil {
		next.prev = e.prev
	}
	if prev := e.prev; prev != nil {
		prev.next = next
	}
	if e == q.head {
		q.head = next
	}
	*e = entry[T]{}
	return next
}

func (q *Queue[T]) Schedule(deadline uint32, args Args[T]) uint32 {
	e := &entry[T]{
		id:    q.nextID(),
		frame: deadline,
		arg:   args,
	}
	q.append(e)
	return e.id
}

func (q *Queue[T]) Cancel(id uint32) bool {
	for it := q.head; it != nil; it = it.next {
		if it.id == id {
			q.removeAndNext(it)
			return true
		}
	}
	return false
}

func (q *Queue[T]) CancelAll() {
	q.head = nil
}

func (q *Queue[T]) ClearObject(obj T) {
	var zero T
	for it := q.head; it != nil; {
		if it.arg.Trigger == obj {
			it = q.removeAndNext(it)
		} else {
			if it.arg.Caller == obj {
				it.arg.Caller = zero
			}
			it = it.next
		}
	}
}

func (q *Queue[T]) EachTriggered(curFrame uint32, fnc func(it Args[T])) {
	for it := q.head; it != nil; {
		if it.frame > curFrame {
			it = it.next
		} else {
			args := it.arg
			it = q.removeAndNext(it)
			fnc(args)
		}
	}
}

func (q *Queue[T]) Len() int {
	cnt := 0
	for it := q.head; it != nil; it = it.next {
		cnt++
	}
	return cnt
}

func (q *Queue[T]) Each(fnc func(id uint32, frame uint32, args *Args[T])) {
	for it := q.head; it != nil; it = it.next {
		fnc(it.id, it.frame, &it.arg)
	}
}
