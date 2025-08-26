package vo

import (
	"fmt"
	"time"
)

type TestID string

func NewTestID(randomStringID string, now time.Time) (TestID, error) {
	var obj = TestID(fmt.Sprintf("OBJ-%s-%s", now.Format("060102"), randomStringID))

	// you may change it as necessary ...

	return obj, nil
}

func (r TestID) String() string {
	return string(r)
}
