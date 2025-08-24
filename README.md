

# att
`import "github.com/cognusion/go-leaktest-att"`

* [Overview](#pkg-overview)
* [Index](#pkg-index)
* [Examples](#pkg-examples)

## <a name="pkg-overview">Overview</a>
Package att (leaktest All The things!) extends fortyw2's leaktest by wrapping it in an ErrorReporter.
When using leaktest for actual tests, the original should be used, passing a *testing.T or *testing.B to it, for
proper error reporting and test failure. If you want to use this in your own programs, however,
possibly only for a few moments or in certain modes, this package helps make that trivially easy.


##### Example :
``` go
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
```



## <a name="pkg-index">Index</a>
* [type ErrorReporter](#ErrorReporter)
  * [func New() *ErrorReporter](#New)
  * [func (m *ErrorReporter) Append(e error)](#ErrorReporter.Append)
  * [func (m *ErrorReporter) Check() func()](#ErrorReporter.Check)
  * [func (m *ErrorReporter) CheckContext(ctx context.Context) func()](#ErrorReporter.CheckContext)
  * [func (m *ErrorReporter) CheckTimeout(timeout time.Duration) func()](#ErrorReporter.CheckTimeout)
  * [func (m *ErrorReporter) Count() int](#ErrorReporter.Count)
  * [func (m *ErrorReporter) Dump()](#ErrorReporter.Dump)
  * [func (m *ErrorReporter) DumpLog(log *log.Logger)](#ErrorReporter.DumpLog)
  * [func (m *ErrorReporter) Errorf(format string, a ...any)](#ErrorReporter.Errorf)
  * [func (m *ErrorReporter) Errors() []error](#ErrorReporter.Errors)
  * [func (m *ErrorReporter) Reset()](#ErrorReporter.Reset)

#### <a name="pkg-examples">Examples</a>
* [Package](#example-)

#### <a name="pkg-files">Package files</a>
[att.go](https://github.com/cognusion/go-leaktest-att/tree/master/att.go)






## <a name="ErrorReporter">type</a> [ErrorReporter](https://github.com/cognusion/go-leaktest-att/tree/master/att.go?s=615:681#L18)
``` go
type ErrorReporter struct {
    // contains filtered or unexported fields
}

```
ErrorReporter is a goro-safe leaktest.ErrorReporter. Use New() as the zero value is unsafe.







### <a name="New">func</a> [New](https://github.com/cognusion/go-leaktest-att/tree/master/att.go?s=742:767#L24)
``` go
func New() *ErrorReporter
```
New returns a reference to an initialized ErrorReporter





### <a name="ErrorReporter.Append">func</a> (\*ErrorReporter) [Append](https://github.com/cognusion/go-leaktest-att/tree/master/att.go?s=860:899#L31)
``` go
func (m *ErrorReporter) Append(e error)
```
Append is an error appender.




### <a name="ErrorReporter.Check">func</a> (\*ErrorReporter) [Check](https://github.com/cognusion/go-leaktest-att/tree/master/att.go?s=2097:2135#L82)
``` go
func (m *ErrorReporter) Check() func()
```
Check is a passthtough from leaktest.Check.




### <a name="ErrorReporter.CheckContext">func</a> (\*ErrorReporter) [CheckContext](https://github.com/cognusion/go-leaktest-att/tree/master/att.go?s=2403:2467#L92)
``` go
func (m *ErrorReporter) CheckContext(ctx context.Context) func()
```
CheckContext is a passthtough from leaktest.CheckContext.




### <a name="ErrorReporter.CheckTimeout">func</a> (\*ErrorReporter) [CheckTimeout](https://github.com/cognusion/go-leaktest-att/tree/master/att.go?s=2228:2294#L87)
``` go
func (m *ErrorReporter) CheckTimeout(timeout time.Duration) func()
```
CheckTimeout is a passthtough from leaktest.CheckTimeout.




### <a name="ErrorReporter.Count">func</a> (\*ErrorReporter) [Count](https://github.com/cognusion/go-leaktest-att/tree/master/att.go?s=1355:1390#L50)
``` go
func (m *ErrorReporter) Count() int
```
Count returns the number of accumulated errors.




### <a name="ErrorReporter.Dump">func</a> (\*ErrorReporter) [Dump](https://github.com/cognusion/go-leaktest-att/tree/master/att.go?s=1510:1540#L57)
``` go
func (m *ErrorReporter) Dump()
```
Dump will Println all of the accumulated errors.




### <a name="ErrorReporter.DumpLog">func</a> (\*ErrorReporter) [DumpLog](https://github.com/cognusion/go-leaktest-att/tree/master/att.go?s=1714:1762#L66)
``` go
func (m *ErrorReporter) DumpLog(log *log.Logger)
```
DumpLog will Println all of the accumulated errors to the specified Logger




### <a name="ErrorReporter.Errorf">func</a> (\*ErrorReporter) [Errorf](https://github.com/cognusion/go-leaktest-att/tree/master/att.go?s=1051:1106#L38)
``` go
func (m *ErrorReporter) Errorf(format string, a ...any)
```
Errorf is a formatted error appender, satisfying leaktest.ErrorReporter.




### <a name="ErrorReporter.Errors">func</a> (\*ErrorReporter) [Errors](https://github.com/cognusion/go-leaktest-att/tree/master/att.go?s=1201:1241#L43)
``` go
func (m *ErrorReporter) Errors() []error
```
Errors returns a slice of the accumulated errors.




### <a name="ErrorReporter.Reset">func</a> (\*ErrorReporter) [Reset](https://github.com/cognusion/go-leaktest-att/tree/master/att.go?s=1946:1977#L75)
``` go
func (m *ErrorReporter) Reset()
```
Reset removes all accumulated errors. Generally only useful in sync.Pool situations.








- - -
Generated by [godoc2md](http://github.com/cognusion/godoc2md)
