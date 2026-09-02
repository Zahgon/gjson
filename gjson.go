package gjson

import (
	"iter"
	"time"
	"unsafe"
)

type Type int

const (
	Null Type = iota

	False

	Number

	String

	True

	JSON
)

func (t Type) String() string { _ = "STUB: not implemented"; return "" }

type Result struct {
	Type Type

	Raw string

	Str string

	Num float64

	Index int

	Indexes []int
}

func (t Result) String() string { _ = "STUB: not implemented"; return "" }

func (t Result) Bool() bool { _ = "STUB: not implemented"; return false }

func (t Result) Int() int64 { _ = "STUB: not implemented"; return 0 }

func f2u(f float64) uint64 { _ = "STUB: not implemented"; return 0 }

func f2i(f float64) int64 { _ = "STUB: not implemented"; return 0 }

func (t Result) Uint() uint64 { _ = "STUB: not implemented"; return 0 }

func (t Result) Float() float64 { _ = "STUB: not implemented"; return 0 }

func (t Result) Time() time.Time { _ = "STUB: not implemented"; return *new(time.Time) }

func (t Result) Array() []Result { _ = "STUB: not implemented"; return nil }

func (t Result) IsObject() bool { _ = "STUB: not implemented"; return false }

func (t Result) IsArray() bool { _ = "STUB: not implemented"; return false }

func (t Result) IsBool() bool { _ = "STUB: not implemented"; return false }

func (t Result) ForEach(iterator func(key, value Result) bool) { _ = "STUB: not implemented"; return }

func (t Result) Map() map[string]Result { _ = "STUB: not implemented"; return nil }

func (t Result) Get(path string) Result { _ = "STUB: not implemented"; return *new(Result) }

type arrayOrMapResult struct {
	a  []Result
	ai []interface{}
	o  map[string]Result
	oi map[string]interface{}
	vc byte
}

func (t Result) arrayOrMap(vc byte, valueize bool) (r arrayOrMapResult) {
	_ = "STUB: not implemented"
	return *new(arrayOrMapResult)
}

func Parse(json string) Result { _ = "STUB: not implemented"; return *new(Result) }

func ParseBytes(json []byte) Result { _ = "STUB: not implemented"; return *new(Result) }

func squash(json string) string { _ = "STUB: not implemented"; return "" }

func tonum(json string) (raw string, num float64) { _ = "STUB: not implemented"; return "", 0 }

func tolit(json string) (raw string) { _ = "STUB: not implemented"; return "" }

func tostr(json string) (raw string, str string) { _ = "STUB: not implemented"; return "", "" }

func (t Result) Exists() bool { _ = "STUB: not implemented"; return false }

func (t Result) Value() interface{} { _ = "STUB: not implemented"; return nil }

func parseString(json string, i int) (int, string, bool, bool) {
	_ = "STUB: not implemented"
	return 0, "", false, false
}

func parseNumber(json string, i int) (int, string) { _ = "STUB: not implemented"; return 0, "" }

func parseLiteral(json string, i int) (int, string) { _ = "STUB: not implemented"; return 0, "" }

type arrayPathResult struct {
	part    string
	path    string
	pipe    string
	piped   bool
	more    bool
	alogok  bool
	arrch   bool
	alogkey string
	query   struct {
		on    bool
		all   bool
		path  string
		op    string
		value string
	}
}

func parseArrayPath(path string) (r arrayPathResult) {
	_ = "STUB: not implemented"
	return *new(arrayPathResult)
}

func parseQuery(query string) (
	path, op, value, remain string, i int, vesc, ok bool,
) {
	_ = "STUB: not implemented"
	return "", "", "", "", 0, false, false
}

func trim(s string) string { _ = "STUB: not implemented"; return "" }

func isDotPiperChar(s string) bool { _ = "STUB: not implemented"; return false }

type objectPathResult struct {
	part  string
	path  string
	pipe  string
	piped bool
	wild  bool
	more  bool
}

func parseObjectPath(path string) (r objectPathResult) {
	_ = "STUB: not implemented"
	return *new(objectPathResult)
}

var vchars = [256]byte{
	'"': 2, '{': 3, '(': 3, '[': 3, '}': 1, ')': 1, ']': 1,
}

func parseSquash(json string, i int) (int, string) { _ = "STUB: not implemented"; return 0, "" }

func parseObject(c *parseContext, i int, path string) (int, bool) {
	_ = "STUB: not implemented"
	return 0, false
}

func matchLimit(str, pattern string) bool { _ = "STUB: not implemented"; return false }

func falseish(t Result) bool { _ = "STUB: not implemented"; return false }

func trueish(t Result) bool { _ = "STUB: not implemented"; return false }

func nullish(t Result) bool { _ = "STUB: not implemented"; return false }

func queryMatches(rp *arrayPathResult, value Result) bool { _ = "STUB: not implemented"; return false }

func parseArray(c *parseContext, i int, path string) (int, bool) {
	_ = "STUB: not implemented"
	return 0, false
}

func splitPossiblePipe(path string) (left, right string, ok bool) {
	_ = "STUB: not implemented"
	return "", "", false
}

func ForEachLine(json string, iterator func(line Result) bool) { _ = "STUB: not implemented"; return }

type subSelector struct {
	name string
	path string
}

func parseSubSelectors(path string) (sels []subSelector, out string, ok bool) {
	_ = "STUB: not implemented"
	return nil, "", false
}

func nameOfLast(path string) string { _ = "STUB: not implemented"; return "" }

func isSimpleName(component string) bool { _ = "STUB: not implemented"; return false }

var hexchars = [...]byte{
	'0', '1', '2', '3', '4', '5', '6', '7', '8', '9',
	'a', 'b', 'c', 'd', 'e', 'f',
}

func appendHex16(dst []byte, x uint16) []byte { _ = "STUB: not implemented"; return nil }

var DisableEscapeHTML = false

func AppendJSONString(dst []byte, s string) []byte { _ = "STUB: not implemented"; return nil }

type parseContext struct {
	json  string
	value Result
	pipe  string
	piped bool
	calcd bool
	lines bool
}

func Get(json, path string) Result { _ = "STUB: not implemented"; return *new(Result) }

func GetBytes(json []byte, path string) Result { _ = "STUB: not implemented"; return *new(Result) }

func runeit(json string) rune { _ = "STUB: not implemented"; return 0 }

func unescape(json string) string { _ = "STUB: not implemented"; return "" }

func (t Result) Less(token Result, caseSensitive bool) bool {
	_ = "STUB: not implemented"
	return false
}

func stringLessInsensitive(a, b string) bool { _ = "STUB: not implemented"; return false }

func parseAny(json string, i int, hit bool) (int, Result, bool) {
	_ = "STUB: not implemented"
	return 0, *new(Result), false
}

func GetMany(json string, path ...string) []Result { _ = "STUB: not implemented"; return nil }

func GetManyBytes(json []byte, path ...string) []Result { _ = "STUB: not implemented"; return nil }

func validpayload(data []byte, i int) (outi int, ok bool) {
	_ = "STUB: not implemented"
	return 0, false
}

func validany(data []byte, i int) (outi int, ok bool) { _ = "STUB: not implemented"; return 0, false }

func validobject(data []byte, i int) (outi int, ok bool) {
	_ = "STUB: not implemented"
	return 0, false
}

func validcolon(data []byte, i int) (outi int, ok bool) { _ = "STUB: not implemented"; return 0, false }

func validcomma(data []byte, i int, end byte) (outi int, ok bool) {
	_ = "STUB: not implemented"
	return 0, false
}

func validarray(data []byte, i int) (outi int, ok bool) { _ = "STUB: not implemented"; return 0, false }

func validstring(data []byte, i int) (outi int, ok bool) {
	_ = "STUB: not implemented"
	return 0, false
}

func validnumber(data []byte, i int) (outi int, ok bool) {
	_ = "STUB: not implemented"
	return 0, false
}

func validtrue(data []byte, i int) (outi int, ok bool) { _ = "STUB: not implemented"; return 0, false }

func validfalse(data []byte, i int) (outi int, ok bool) { _ = "STUB: not implemented"; return 0, false }

func validnull(data []byte, i int) (outi int, ok bool) { _ = "STUB: not implemented"; return 0, false }

func Valid(json string) bool { _ = "STUB: not implemented"; return false }

func ValidBytes(json []byte) bool { _ = "STUB: not implemented"; return false }

func parseUint(s string) (uint64, bool) { _ = "STUB: not implemented"; return 0, false }

func parseInt(s string) (int64, bool) { _ = "STUB: not implemented"; return 0, false }

func safeInt(f float64) (n int64, ok bool) { _ = "STUB: not implemented"; return 0, false }

func execStatic(json, path string) (pathOut, res string, ok bool) {
	_ = "STUB: not implemented"
	return "", "", false
}

func execModifier(json, path string) (pathOut, res string, ok bool) {
	_ = "STUB: not implemented"
	return "", "", false
}

func unwrap(json string) string { _ = "STUB: not implemented"; return "" }

var DisableModifiers = false

var modifiers map[string]func(json, arg string) string

func init() {
	modifiers = map[string]func(json, arg string) string{
		"pretty":  modPretty,
		"ugly":    modUgly,
		"reverse": modReverse,
		"this":    modThis,
		"flatten": modFlatten,
		"join":    modJoin,
		"valid":   modValid,
		"keys":    modKeys,
		"values":  modValues,
		"tostr":   modToStr,
		"fromstr": modFromStr,
		"group":   modGroup,
		"dig":     modDig,
	}
}

func AddModifier(name string, fn func(json, arg string) string) { _ = "STUB: not implemented"; return }

func ModifierExists(name string, fn func(json, arg string) string) bool {
	_ = "STUB: not implemented"
	return false
}

func cleanWS(s string) string { _ = "STUB: not implemented"; return "" }

func modPretty(json, arg string) string { _ = "STUB: not implemented"; return "" }

func modThis(json, arg string) string { _ = "STUB: not implemented"; return "" }

func modUgly(json, arg string) string { _ = "STUB: not implemented"; return "" }

func modReverse(json, arg string) string { _ = "STUB: not implemented"; return "" }

func modFlatten(json, arg string) string { _ = "STUB: not implemented"; return "" }

func modKeys(json, arg string) string { _ = "STUB: not implemented"; return "" }

func modValues(json, arg string) string { _ = "STUB: not implemented"; return "" }

func modJoin(json, arg string) string { _ = "STUB: not implemented"; return "" }

func modValid(json, arg string) string { _ = "STUB: not implemented"; return "" }

func modFromStr(json, arg string) string { _ = "STUB: not implemented"; return "" }

func modToStr(str, arg string) string { _ = "STUB: not implemented"; return "" }

func modGroup(json, arg string) string { _ = "STUB: not implemented"; return "" }

type stringHeader struct {
	data unsafe.Pointer
	len  int
}

type sliceHeader struct {
	data unsafe.Pointer
	len  int
	cap  int
}

func getBytes(json []byte, path string) Result { _ = "STUB: not implemented"; return *new(Result) }

func fillIndex(json string, c *parseContext) { _ = "STUB: not implemented"; return }

func stringBytes(s string) []byte { _ = "STUB: not implemented"; return nil }

func bytesString(b []byte) string { _ = "STUB: not implemented"; return "" }

func revSquash(json string) string { _ = "STUB: not implemented"; return "" }

func (t Result) Paths(json string) []string { _ = "STUB: not implemented"; return nil }

func (t Result) Path(json string) string { _ = "STUB: not implemented"; return "" }

func isSafePathKeyChar(c byte) bool { _ = "STUB: not implemented"; return false }

func Escape(comp string) string { _ = "STUB: not implemented"; return "" }

func parseRecursiveDescent(all []Result, parent Result, path string) []Result {
	_ = "STUB: not implemented"
	return nil
}

func modDig(json, arg string) string { _ = "STUB: not implemented"; return "" }

func (t Result) All() iter.Seq2[Result, Result] { _ = "STUB: not implemented"; return nil }

func (t Result) Keys() iter.Seq[Result] { _ = "STUB: not implemented"; return nil }

func (t Result) Values() iter.Seq[Result] { _ = "STUB: not implemented"; return nil }
