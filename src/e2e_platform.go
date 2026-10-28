package opennox

import (
	"sync"
	"time"
)

func newPlayformE2E() *platformE2E {
	p := &platformE2E{}
	// Same as C rand without srand.
	p.RandSeed(1)
	return p
}

type platformE2E struct {
	mu    sync.Mutex
	t     time.Duration
	loops int64 // main loop iterations
	rnd   glibcRand
}

// steps returns the clock of the E2E steps: the number of main loop iterations, as the original
// E2E mode schedules its events (loop_ticks in the C platform code). Unlike the time, it does not
// depend on how long the game sleeps, e.g. while connecting to a server.
func (p *platformE2E) steps() time.Duration {
	p.mu.Lock()
	defer p.mu.Unlock()
	return time.Duration(p.loops)
}

func (p *platformE2E) tick(dt time.Duration) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.loops++
	p.t += dt
}

func (p *platformE2E) Ticks() time.Duration {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.t
}

// Sleep advances the time, and also waits in real time: the game sleeps while it waits for
// a server, which runs in real time.
func (p *platformE2E) Sleep(dt time.Duration) {
	p.mu.Lock()
	p.t += dt
	p.mu.Unlock()
	time.Sleep(dt)
}

// TimeSeed returns the number of main loop iterations, as the original E2E mode does
// (loop_ticks in the C platform code): unlike the time, it does not depend on how long
// the game sleeps, e.g. while connecting.
func (p *platformE2E) TimeSeed() int64 {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.loops
}

func (p *platformE2E) RandInt() int {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.rnd.Int()
}

func (p *platformE2E) RandSeed(seed int64) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.rnd.Seed(uint32(seed))
}

func (p *platformE2E) RandSeedTime() {
	p.RandSeed(p.TimeSeed())
}

// glibcRand produces the same numbers as rand and srand of glibc (the TYPE_3 additive generator),
// which the original E2E mode uses: tests compare runs of both, so they must make the same random choices.
type glibcRand struct {
	r [34]int32
	i int
}

func (g *glibcRand) Seed(seed uint32) {
	if seed == 0 {
		seed = 1
	}
	var r [344]int32
	r[0] = int32(seed)
	for i := 1; i < 31; i++ {
		hi, lo := r[i-1]/127773, r[i-1]%127773
		w := 16807*lo - 2836*hi
		if w < 0 {
			w += 2147483647
		}
		r[i] = w
	}
	for i := 31; i < 34; i++ {
		r[i] = r[i-31]
	}
	for i := 34; i < 344; i++ {
		r[i] = int32(uint32(r[i-31]) + uint32(r[i-3]))
	}
	copy(g.r[:], r[344-34:])
	g.i = 0
}

// Int returns a number in [0, 2^31).
func (g *glibcRand) Int() int {
	// g.r is a ring of the last 34 values, g.i is the oldest one.
	v := int32(uint32(g.r[(g.i+3)%34]) + uint32(g.r[(g.i+31)%34]))
	g.r[g.i] = v
	g.i = (g.i + 1) % 34
	return int(uint32(v) >> 1)
}
