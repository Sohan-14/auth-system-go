package config

import (
	"fmt"
	"log/slog"
	"slices"
	"strconv"
	"strings"
	"time"
)

func asString(s string) (string, error) {
	return s, nil
}

func asBool(s string) (bool, error) {
	return strconv.ParseBool(s)
}

func asInt(s string) (int, error) {
	return strconv.Atoi(s)
}

func asInt32(s string) (int32, error) {
	v, err := strconv.ParseInt(s, 10, 32)
	if err != nil {
		return 0, err
	}
	return int32(v), nil
}

func asInt64(s string) (int64, error) {
	return strconv.ParseInt(s, 10, 64)
}

func asDuration(s string) (time.Duration, error) {
	return time.ParseDuration(s)
}

func asLevel(s string) (slog.Level, error) {
	var l slog.Level
	if err := l.UnmarshalText([]byte(s)); err != nil {
		return 0, err
	}
	return l, nil
}

// oneOf returns a parser that accepts only the allowed values, ignoring case.
// Allowed values must be lowercase.
func oneOf[T ~string](allowed ...T) func(string) (T, error) {
	return func(s string) (T, error) {
		v := T(strings.ToLower(s))
		if !slices.Contains(allowed, v) {
			var zero T
			return zero, fmt.Errorf("%q is not allowed, want one of %v", s, allowed)
		}
		return v, nil
	}
}

// asStringList parses a comma-separated list and drops blank items.
func asStringList(s string) ([]string, error) {
	var out []string
	for _, p := range strings.Split(s, ",") {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out, nil
}
