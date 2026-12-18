package roombook

import "sync"

const DummyPassword = "roombook-dummy-login"

var dummyOnce sync.Once
var dummyRecord string

func DummyHash() string {
	dummyOnce.Do(func() {
		var e error
		dummyRecord, e = HashPassword(DummyPassword, HashCost)
		if e != nil {
			panic(e)
		}
	})
	return dummyRecord
}
