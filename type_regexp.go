package otto

import (
	"fmt"
	"regexp"
	"unicode/utf8"

	"github.com/robertkrimen/otto/parser"
)

type regExpObject struct {
	regularExpression *regexp.Regexp
	source            string
	flags             string
	lastPosition      stringPosition // where the last global search ended or failed
	global            bool
	ignoreCase        bool
	multiline         bool
}

// stringPosition is a position in target as both a UTF-16 index and a byte offset.
type stringPosition struct {
	target string
	index  int
	offset int
}

func (rt *runtime) newRegExpObject(pattern string, flags string) *object {
	o := rt.newObject()
	o.class = classRegExpName

	global := false
	ignoreCase := false
	multiline := false
	re2flags := ""

	// TODO Maybe clean up the panicking here... TypeError, SyntaxError, ?

	for _, chr := range flags {
		switch chr {
		case 'g':
			if global {
				panic(rt.panicSyntaxError("newRegExpObject: %s %s", pattern, flags))
			}
			global = true
		case 'm':
			if multiline {
				panic(rt.panicSyntaxError("newRegExpObject: %s %s", pattern, flags))
			}
			multiline = true
			re2flags += "m"
		case 'i':
			if ignoreCase {
				panic(rt.panicSyntaxError("newRegExpObject: %s %s", pattern, flags))
			}
			ignoreCase = true
			re2flags += "i"
		}
	}

	re2pattern, err := parser.TransformRegExp(pattern)
	if err != nil {
		panic(rt.panicTypeError("Invalid regular expression: %s", err.Error()))
	}
	if len(re2flags) > 0 {
		re2pattern = fmt.Sprintf("(?%s:%s)", re2flags, re2pattern)
	}

	regularExpression, err := regexp.Compile(re2pattern)
	if err != nil {
		panic(rt.panicSyntaxError("Invalid regular expression: %s", err.Error()[22:]))
	}

	o.value = regExpObject{
		regularExpression: regularExpression,
		global:            global,
		ignoreCase:        ignoreCase,
		multiline:         multiline,
		source:            pattern,
		flags:             flags,
	}
	o.defineProperty("global", boolValue(global), 0, false)
	o.defineProperty("ignoreCase", boolValue(ignoreCase), 0, false)
	o.defineProperty("multiline", boolValue(multiline), 0, false)
	o.defineProperty("lastIndex", intValue(0), 0o100, false)
	o.defineProperty("source", stringValue(pattern), 0, false)
	return o
}

func (o *object) regExpValue() regExpObject {
	value, _ := o.value.(regExpObject)
	return value
}

// moveTo moves p to index, and reports false if index is out of range.
// An index inside a surrogate pair moves p past the pair, as UTF-8 can't split it.
func (p *stringPosition) moveTo(index int64) bool {
	if index < 0 || index > int64(len(p.target)) {
		return false
	}
	// Walk back from the last position, or forward from the start if that is closer.
	if index < int64(p.index)/2 {
		p.index, p.offset = 0, 0
	}
	for int64(p.index) > index {
		chr, size := utf8.DecodeLastRuneInString(p.target[:p.offset])
		p.offset -= size
		p.index--
		if chr > 0xFFFF {
			p.index--
		}
	}
	from := p.offset
	for i, chr := range p.target[from:] {
		p.offset = from + i
		if int64(p.index) >= index {
			return true
		}
		p.index++
		if chr > 0xFFFF {
			p.index++
		}
	}
	p.offset = len(p.target)
	return int64(p.index) >= index
}

func execRegExp(this *object, target string) (bool, []int) {
	if this.class != classRegExpName {
		panic(this.runtime.panicTypeError("Calling RegExp.exec on a non-RegExp object"))
	}
	index := this.get("lastIndex").number().int64
	global := this.get("global").bool()
	if !global {
		index = 0
	}

	regExp := this.regExpValue()
	// lastIndex counts UTF-16 code units, but the regexp package counts bytes.
	// Loops over a long string resume from the last position to avoid counting from its start.
	start := regExp.lastPosition
	if start.target != target {
		start = stringPosition{target: target}
	}

	var result []int
	if start.moveTo(index) {
		result = regExp.regularExpression.FindStringSubmatchIndex(target[start.offset:])
	}

	if result == nil {
		if global {
			regExp.lastPosition = start
			this.value = regExp
		}
		this.put("lastIndex", intValue(0), true)
		return false, nil
	}

	// We do this shift here because the .FindStringSubmatchIndex above
	// was done on a local subordinate slice of the string, not the whole string
	for index, offset := range result {
		if offset != -1 {
			result[index] += start.offset
		}
	}
	if global {
		end := start.index + utf16Length(target[start.offset:result[1]])
		regExp.lastPosition = stringPosition{target: target, index: end, offset: result[1]}
		this.value = regExp
		this.put("lastIndex", intValue(end), true)
	}

	return true, result
}

func execResultToArray(rt *runtime, target string, result []int) *object {
	captureCount := len(result) / 2
	valueArray := make([]Value, captureCount)
	for index := range captureCount {
		offset := 2 * index
		if result[offset] != -1 {
			valueArray[index] = stringValue(target[result[offset]:result[offset+1]])
		} else {
			valueArray[index] = Value{}
		}
	}
	matchIndex := result[0]
	if matchIndex != 0 {
		// Find the utf16 index in the string, not the byte index.
		matchIndex = utf16Length(target[:matchIndex])
	}
	match := rt.newArrayOf(valueArray)
	match.defineProperty("input", stringValue(target), 0o111, false)
	match.defineProperty("index", intValue(matchIndex), 0o111, false)
	return match
}
