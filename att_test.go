package att

import (
	"testing"
	"time"

	. "github.com/smartystreets/goconvey/convey"
)

func Example() {
	er := New()
	defer er.Dump()
	defer er.Check()() // note the *two* sets of parens!

	// do some stuff
	// at the end, if no additional goros are still running when er.Check()'s closure fires,
	// then when Dump() fires, there is nothing to dump, otherwise there is!

	// or maybe somewhere else you want to save an error for later:
	var err error
	er.Append(err)

	// or even unformatted
	er.Errorf("This crazy! %s, %d", "So crazy", 42)

	// Maybe not, though
	er.Reset()
}

func testFunc(c C, er *ErrorReporter, assert Assertion, count int) {
	c.So(er.Count(), assert, count)

}

func Test_ATT_NoGoros(t *testing.T) {
	Convey("When a leakcheck is requested, and there are no extra goros, there are no accumulated errors.", t, func(c C) {
		er := New()
		defer testFunc(c, er, ShouldEqual, 0) // there should be zero error messages
		defer er.Check()()
	})
}

func Test_ATT_Leak(t *testing.T) {

	Convey("When a leakcheck is requested, and there there is an extra running goro, there accumulated errors.", t, func(c C) {
		er := New()
		defer testFunc(c, er, ShouldEqual, 2) // there should be 2 error messages
		defer er.CheckTimeout(1 * time.Second)()

		go func() {
			<-time.After(10 * time.Second)
		}()
	})

}
