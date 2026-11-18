package ops

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"
	_ "time/tzdata" // embed the IANA timezone database for CGO-free builds

	"cyberchefgo/internal/engine"
)

var utilsMoreTimeUnits = []string{"Seconds (s)", "Milliseconds (ms)", "Microseconds (μs)", "Nanoseconds (ns)"}

var utilsMoreBuiltinFormats = []string{
	"Standard date and time", "American-style date and time", "International date and time",
	"Verbose date and time", "UNIX timestamp (seconds)", "UNIX timestamp offset (milliseconds)", "Automatic",
}

var utilsMoreBuiltinFormatValues = []string{
	"DD/MM/YYYY HH:mm:ss", "MM/DD/YYYY HH:mm:ss", "YYYY-MM-DD HH:mm:ss",
	"dddd Do MMMM YYYY HH:mm:ss Z z", "X", "x", "",
}

var utilsMoreTimezones = []string{
	"UTC", "America/New_York", "America/Chicago", "America/Denver", "America/Los_Angeles",
	"America/Sao_Paulo", "Europe/London", "Europe/Paris", "Europe/Berlin", "Europe/Moscow",
	"Asia/Dubai", "Asia/Kolkata", "Asia/Shanghai", "Asia/Tokyo", "Asia/Seoul",
	"Australia/Sydney", "Pacific/Auckland", "Etc/GMT", "Etc/GMT+12", "Etc/GMT-14",
}

const utilsMoreFormatExamples = `Format string tokens:
YYYY - 4 digit year, YY - 2 digit year, MMMM - full month, MMM - short month,
MM - 2 digit month, DD - 2 digit day, Do - ordinal day, dddd - full weekday,
ddd - short weekday, HH/H - 24 hour, hh/h - 12 hour, mm/m - minutes,
ss/s - seconds, SSS - milliseconds, A/a - AM/PM, Z/ZZ - UTC offset,
X - UNIX seconds, x - UNIX milliseconds.`

func utilsMoreRegisterDateTime(reg *engine.Registry) {
	// Get Time
	reg.Register(utilsMoreStringOp("Get_Time", "Get Time", "Date / Time", []engine.Ingredient{
		utilsMoreOption("Granularity", utilsMoreTimeUnits),
	}, func(_ []byte, a []any) (string, error) {
		now := time.Now()
		switch engine.ArgString(a, 0, "Seconds (s)") {
		case "Nanoseconds (ns)":
			return strconv.FormatInt(now.UnixNano(), 10), nil
		case "Microseconds (μs)":
			return strconv.FormatInt(now.UnixNano()/1000, 10), nil
		case "Milliseconds (ms)":
			return strconv.FormatInt(now.UnixMilli(), 10), nil
		case "Seconds (s)":
			return strconv.FormatInt(now.Unix(), 10), nil
		default:
			return "", fmt.Errorf("unknown granularity value")
		}
	}))

	// Parse DateTime
	reg.Register(utilsMoreStringOp("Parse_DateTime", "Parse DateTime", "Date / Time", []engine.Ingredient{
		utilsMoreOption("Built in formats", utilsMoreBuiltinFormats),
		utilsMoreBinaryString("Input format string", "DD/MM/YYYY HH:mm:ss"),
		utilsMoreOption("Input timezone", utilsMoreTimezones),
	}, func(b []byte, a []any) (string, error) {
		format := utilsMoreStripFormatBrackets(engine.ArgString(a, 1, "DD/MM/YYYY HH:mm:ss"))
		tz := engine.ArgString(a, 2, "UTC")
		t, err := utilsMoreParseMoment(string(b), format, tz)
		if err != nil {
			return "Invalid format.\n\n" + utilsMoreFormatExamples, nil
		}
		_, offset := t.Zone()
		_, janOffset := time.Date(t.Year(), 1, 1, 0, 0, 0, 0, t.Location()).Zone()
		return fmt.Sprintf("Date: %s\nTime: %s\nPeriod: %s\nTimezone: %s\nUTC offset: %s\n\nDaylight Saving Time: %t\nLeap year: %t\nDays in this month: %d\n\nDay of year: %d\nWeek number: %d\nQuarter: %d",
			utilsMoreFormatMoment(t, "dddd Do MMMM YYYY"),
			t.Format("15:04:05"),
			t.Format("PM"),
			t.Format("MST"),
			utilsMoreFormatMoment(t, "ZZ"),
			offset != janOffset,
			utilsMoreLeapYear(t.Year()),
			utilsMoreDaysInMonth(t.Year(), t.Month()),
			t.YearDay(),
			utilsMoreWeekNumber(t),
			(int(t.Month())-1)/3+1), nil
	}))

	// DateTime Delta
	reg.Register(utilsMoreStringOp("DateTime_Delta", "DateTime Delta", "Date / Time", []engine.Ingredient{
		utilsMoreOption("Built in formats", utilsMoreBuiltinFormats),
		utilsMoreBinaryString("Input format string", "DD/MM/YYYY HH:mm:ss"),
		utilsMoreOption("Time Operation", []string{"Add", "Subtract"}),
		utilsMoreNumber("Days", 0),
		utilsMoreNumber("Hours", 0),
		utilsMoreNumber("Minutes", 0),
		utilsMoreNumber("Seconds", 0),
	}, func(b []byte, a []any) (string, error) {
		format := engine.ArgString(a, 1, "DD/MM/YYYY HH:mm:ss")
		t, err := utilsMoreParseMoment(string(b), utilsMoreStripFormatBrackets(format), "UTC")
		if err != nil {
			return "Invalid format.\n\n" + utilsMoreFormatExamples, nil
		}
		sign := 1
		if engine.ArgString(a, 2, "Add") != "Add" {
			sign = -1
		}
		d := time.Duration(sign) * (time.Duration(engine.ArgInt(a, 3, 0))*24*time.Hour +
			time.Duration(engine.ArgInt(a, 4, 0))*time.Hour +
			time.Duration(engine.ArgInt(a, 5, 0))*time.Minute +
			time.Duration(engine.ArgInt(a, 6, 0))*time.Second)
		return utilsMoreFormatMoment(t.Add(d), utilsMoreStripFormatBrackets(format)), nil
	}))

	// Translate DateTime Format
	reg.Register(utilsMoreStringOp("Translate_DateTime_Format", "Translate DateTime Format", "Date / Time", []engine.Ingredient{
		utilsMoreOption("Built in formats", utilsMoreBuiltinFormats),
		utilsMoreBinaryString("Input format string", "DD/MM/YYYY HH:mm:ss"),
		utilsMoreOption("Input timezone", utilsMoreTimezones),
		utilsMoreBinaryString("Output format string", "dddd Do MMMM YYYY HH:mm:ss Z z"),
		utilsMoreOption("Output timezone", utilsMoreTimezones),
	}, func(b []byte, a []any) (string, error) {
		inFormat := utilsMoreStripFormatBrackets(engine.ArgString(a, 1, "DD/MM/YYYY HH:mm:ss"))
		outFormat := utilsMoreStripFormatBrackets(engine.ArgString(a, 3, "dddd Do MMMM YYYY HH:mm:ss Z z"))
		t, err := utilsMoreParseMoment(string(b), inFormat, engine.ArgString(a, 2, "UTC"))
		if err != nil {
			return "Invalid format.", nil
		}
		loc, err := time.LoadLocation(engine.ArgString(a, 4, "UTC"))
		if err == nil {
			t = t.In(loc)
		}
		return utilsMoreFormatMoment(t, outFormat), nil
	}))
}

func utilsMoreStripFormatBrackets(s string) string {
	return strings.NewReplacer("<", "", ">", "").Replace(utilsMoreParseBinaryString(s))
}

// ---------------------------------------------------------------------------
// Moment.js-style format parser and formatter
// ---------------------------------------------------------------------------

type utilsMoreMomentToken struct {
	text    string
	literal bool
}

var utilsMoreMomentTokenOrder = []string{
	"DDDD", "DDDo", "MMMM", "dddd", "SSS", "YYYY", "MMM", "ddd", "DDD", "Do",
	"ZZ", "YY", "MM", "DD", "HH", "hh", "mm", "ss", "Q", "X", "x", "A", "a", "Z",
	"M", "D", "H", "h", "m", "s",
}

func utilsMoreTokenizeFormat(format string) []utilsMoreMomentToken {
	var tokens []utilsMoreMomentToken
	for i := 0; i < len(format); {
		if format[i] == '[' {
			if end := strings.IndexByte(format[i+1:], ']'); end >= 0 {
				tokens = append(tokens, utilsMoreMomentToken{format[i+1 : i+1+end], true})
				i += end + 2
				continue
			}
		}
		if format[i] == '\\' && i+1 < len(format) {
			tokens = append(tokens, utilsMoreMomentToken{format[i+1 : i+2], true})
			i += 2
			continue
		}
		matched := ""
		for _, tok := range utilsMoreMomentTokenOrder {
			if strings.HasPrefix(format[i:], tok) {
				matched = tok
				break
			}
		}
		if matched != "" {
			tokens = append(tokens, utilsMoreMomentToken{matched, false})
			i += len(matched)
		} else {
			tokens = append(tokens, utilsMoreMomentToken{format[i : i+1], true})
			i++
		}
	}
	return tokens
}

var (
	utilsMoreMonthNames = []string{"January", "February", "March", "April", "May", "June", "July", "August", "September", "October", "November", "December"}
	utilsMoreMonthShort = []string{"Jan", "Feb", "Mar", "Apr", "May", "Jun", "Jul", "Aug", "Sep", "Oct", "Nov", "Dec"}
	utilsMoreDayNames   = []string{"Sunday", "Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday"}
	utilsMoreDayShort   = []string{"Sun", "Mon", "Tue", "Wed", "Thu", "Fri", "Sat"}
)

func utilsMoreMomentPattern(tok string) string {
	switch tok {
	case "YYYY":
		return `\d{4}`
	case "YY":
		return `\d{2}`
	case "MMMM", "dddd":
		return `[A-Za-z]+`
	case "MMM", "ddd":
		return `[A-Za-z]{3,}`
	case "M", "MM", "D", "DD", "Do", "H", "HH", "h", "hh", "m", "mm", "s", "ss", "Q":
		if tok == "Do" {
			return `\d{1,2}(?:st|nd|rd|th)?`
		}
		return `\d{1,2}`
	case "DDD", "DDDD":
		return `\d{1,3}`
	case "SSS":
		return `\d{1,3}`
	case "A", "a":
		return `[AaPp][Mm]`
	case "Z":
		return `(?:Z|[+-]\d{2}:?\d{2})`
	case "ZZ":
		return `(?:Z|[+-]\d{4})`
	case "X", "x":
		return `-?\d+`
	default:
		return regexp.QuoteMeta(tok)
	}
}

func utilsMoreParseMoment(input, format, tzName string) (time.Time, error) {
	loc, err := time.LoadLocation(tzName)
	if err != nil {
		loc = time.UTC
	}
	tokens := utilsMoreTokenizeFormat(format)
	var re strings.Builder
	re.WriteString("(?i)^")
	captureIndex := 0
	captures := make([]string, len(tokens))
	for _, tok := range tokens {
		if tok.literal {
			re.WriteString(regexp.QuoteMeta(tok.text))
		} else {
			captures[captureIndex] = tok.text
			re.WriteString("(?P<g")
			re.WriteString(strconv.Itoa(captureIndex))
			re.WriteString(">")
			re.WriteString(utilsMoreMomentPattern(tok.text))
			re.WriteString(")")
			captureIndex++
		}
	}
	re.WriteString("$")
	rx, err := regexp.Compile(re.String())
	if err != nil {
		return time.Time{}, err
	}
	m := rx.FindStringSubmatch(input)
	if m == nil {
		return time.Time{}, fmt.Errorf("input does not match format %q", format)
	}
	now := time.Now().In(loc)
	year, month, day := now.Year(), int(now.Month()), 1
	hour, minute, second, nsec := 0, 0, 0, 0
	hour12, has12Hour, isPM := 0, false, false
	capIdx := 0
	for _, tok := range tokens {
		if tok.literal {
			continue
		}
		value := m[rx.SubexpIndex("g"+strconv.Itoa(capIdx))]
		capIdx++
		switch tok.text {
		case "YYYY":
			year, _ = strconv.Atoi(value)
		case "YY":
			v, _ := strconv.Atoi(value)
			if v >= 70 {
				year = 1900 + v
			} else {
				year = 2000 + v
			}
		case "MMMM", "MMM":
			month = utilsMoreMonthIndex(value)
			if month == 0 {
				return time.Time{}, fmt.Errorf("unknown month %q", value)
			}
		case "M", "MM":
			month, _ = strconv.Atoi(value)
		case "D", "DD", "Do":
			day, _ = strconv.Atoi(strings.TrimRight(value, "stdnrh"))
		case "H", "HH":
			hour, _ = strconv.Atoi(value)
		case "h", "hh":
			hour12, _ = strconv.Atoi(value)
			has12Hour = true
		case "m", "mm":
			minute, _ = strconv.Atoi(value)
		case "s", "ss":
			second, _ = strconv.Atoi(value)
		case "SSS":
			ms, _ := strconv.Atoi(value)
			for len(value) < 3 {
				ms *= 10
				value += "0"
			}
			nsec = ms * int(time.Millisecond)
		case "A", "a":
			isPM = strings.EqualFold(value, "PM")
		case "X", "x":
			v, err := strconv.ParseInt(value, 10, 64)
			if err != nil {
				return time.Time{}, err
			}
			if tok.text == "X" {
				return time.Unix(v, 0).In(loc), nil
			}
			return time.UnixMilli(v).In(loc), nil
		}
	}
	if has12Hour {
		hour = hour12 % 12
		if isPM {
			hour += 12
		}
	}
	if month < 1 || month > 12 || day < 1 || day > 31 || hour > 23 || minute > 59 || second > 59 {
		return time.Time{}, fmt.Errorf("date out of range")
	}
	t := time.Date(year, time.Month(month), day, hour, minute, second, nsec, loc)
	if t.Day() != day || int(t.Month()) != month {
		return time.Time{}, fmt.Errorf("date out of range")
	}
	return t, nil
}

func utilsMoreMonthIndex(s string) int {
	for i, name := range utilsMoreMonthNames {
		if strings.EqualFold(s, name) || strings.EqualFold(s, utilsMoreMonthShort[i]) {
			return i + 1
		}
	}
	return 0
}

func utilsMoreOrdinal(n int) string {
	suffix := "th"
	if n%100 < 10 || n%100 >= 20 {
		switch n % 10 {
		case 1:
			suffix = "st"
		case 2:
			suffix = "nd"
		case 3:
			suffix = "rd"
		}
	}
	return strconv.Itoa(n) + suffix
}

func utilsMoreFormatMoment(t time.Time, format string) string {
	var out strings.Builder
	for _, tok := range utilsMoreTokenizeFormat(format) {
		if tok.literal {
			out.WriteString(tok.text)
			continue
		}
		switch tok.text {
		case "YYYY":
			out.WriteString(t.Format("2006"))
		case "YY":
			out.WriteString(t.Format("06"))
		case "MMMM":
			out.WriteString(utilsMoreMonthNames[int(t.Month())-1])
		case "MMM":
			out.WriteString(utilsMoreMonthShort[int(t.Month())-1])
		case "MM":
			out.WriteString(t.Format("01"))
		case "M":
			out.WriteString(strconv.Itoa(int(t.Month())))
		case "DD":
			out.WriteString(t.Format("02"))
		case "D":
			out.WriteString(strconv.Itoa(t.Day()))
		case "Do":
			out.WriteString(utilsMoreOrdinal(t.Day()))
		case "DDD":
			out.WriteString(strconv.Itoa(t.YearDay()))
		case "DDDD":
			out.WriteString(fmt.Sprintf("%03d", t.YearDay()))
		case "DDDo":
			out.WriteString(utilsMoreOrdinal(t.YearDay()))
		case "dddd":
			out.WriteString(utilsMoreDayNames[int(t.Weekday())])
		case "ddd":
			out.WriteString(utilsMoreDayShort[int(t.Weekday())])
		case "HH":
			out.WriteString(t.Format("15"))
		case "H":
			out.WriteString(strconv.Itoa(t.Hour()))
		case "hh":
			out.WriteString(t.Format("03"))
		case "h":
			h := t.Hour() % 12
			if h == 0 {
				h = 12
			}
			out.WriteString(strconv.Itoa(h))
		case "mm":
			out.WriteString(t.Format("04"))
		case "m":
			out.WriteString(strconv.Itoa(t.Minute()))
		case "ss":
			out.WriteString(t.Format("05"))
		case "s":
			out.WriteString(strconv.Itoa(t.Second()))
		case "SSS":
			out.WriteString(fmt.Sprintf("%03d", t.Nanosecond()/int(time.Millisecond)))
		case "A":
			out.WriteString(t.Format("PM"))
		case "a":
			out.WriteString(strings.ToLower(t.Format("PM")))
		case "Z":
			out.WriteString(t.Format("-07:00"))
		case "ZZ":
			out.WriteString(t.Format("-0700"))
		case "z":
			out.WriteString(t.Format("MST"))
		case "X":
			out.WriteString(strconv.FormatInt(t.Unix(), 10))
		case "x":
			out.WriteString(strconv.FormatInt(t.UnixMilli(), 10))
		case "Q":
			out.WriteString(strconv.Itoa((int(t.Month())-1)/3 + 1))
		}
	}
	return out.String()
}

func utilsMoreLeapYear(y int) bool {
	return y%4 == 0 && (y%100 != 0 || y%400 == 0)
}

func utilsMoreDaysInMonth(y int, m time.Month) int {
	return time.Date(y, m+1, 0, 0, 0, 0, 0, time.UTC).Day()
}

func utilsMoreWeekNumber(t time.Time) int {
	_, week := t.ISOWeek()
	return week
}
