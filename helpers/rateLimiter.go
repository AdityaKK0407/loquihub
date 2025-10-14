package helpers

import (
	"golang.org/x/time/rate"
	"sync"
	"time"
)

type Visitor struct {
	limiter  *rate.Limiter
	lastSeen time.Time
}

var visitors = make(map[string]*Visitor)

var mutex sync.Mutex

func GetVisitors(ip string) *rate.Limiter {
	mutex.Lock()

	defer mutex.Unlock()

	v, exists := visitors[ip]

	if !exists {
		limiter := rate.NewLimiter(2, 5)
		visitors[ip] = &Visitor{limiter: limiter, lastSeen: time.Now()}
		return limiter
	}

	v.lastSeen = time.Now()
	return v.limiter
}

func CleanVisitors() {
	for {
		time.Sleep(time.Minute)

		mutex.Lock()
		for ip, v := range visitors {
			if time.Since(v.lastSeen) > time.Minute {
				delete(visitors, ip)
			}
		}

		mutex.Unlock()
	}
}
