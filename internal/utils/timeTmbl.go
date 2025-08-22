package utils

import (
	"html/template"
	"strconv"
	"time"
)

func FormatTime(t time.Time) string {
    now := time.Now()
    diff := now.Sub(t)
    
    switch {
	case diff < time.Second:
		return "Just now"
    case diff < time.Minute:
        seconds := int(diff.Seconds())
		return pluralize(seconds, "second") + " ago"
    case diff < time.Hour:
        minutes := int(diff.Minutes())
        return pluralize(minutes, "minute") + " ago"
    case diff < 24*time.Hour:
        hours := int(diff.Hours())
        return pluralize(hours, "hour") + " ago"
    case diff < 7*24*time.Hour:
        days := int(diff.Hours() / 24)
        return pluralize(days, "day") + " ago"
    default:
        return t.Format("Jan 2, 2006")
    }
}

func pluralize(count int, unit string) string {
    if count == 1 {
        return "1 " + unit
    }
    return strconv.Itoa(count) + " " + unit + "s"
}


var TemplateFuncs = template.FuncMap{
	"formatTime": FormatTime,
}