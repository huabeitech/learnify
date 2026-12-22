package scorm

import (
	"crypto/rand"
	"sync"
	"time"

	"learnify/server/internal/storage"
)

type Session struct {
	ItemCount                                  int
	PriorSeconds                               int64
	User, Origin, Version                      string
	Enrollment, Chapter, Package, Organization uint64
	Item                                       Item
	Review                                     bool
	Location                                   storage.Location
	Expiry                                     time.Time
}

var sessions sync.Map

func Start(s Session) string {
	key := rand.Text()
	s.Expiry = time.Now().Add(4 * time.Hour)
	sessions.Store(key, s)
	time.AfterFunc(4*time.Hour, func() { sessions.Delete(key) })
	return key
}
func Lookup(key string) (Session, bool) {
	v, ok := sessions.Load(key)
	if !ok {
		return Session{}, false
	}
	s := v.(Session)
	return s, time.Now().Before(s.Expiry)
}
