package backlog

import (
	"fmt"
	"net/url"
	"reflect"
	"strconv"
	"strings"
)

// IDOrKey accepts a string key or an integer ID.
type IDOrKey = any

// Params holds form values. Values may be strings, booleans, numbers, slices
// of those types, or nil. Array-valued customField_ keys use indexed brackets.
type Params map[string]any

// Ptr returns a pointer to value for optional fields.
func Ptr[T any](value T) *T { return &value }

type requestPath struct {
	value string
	err   error
}

type filePath string

var componentEscapes = strings.NewReplacer(
	"+", "%20", "%21", "!", "%27", "'", "%28", "(", "%29", ")", "%2A", "*",
)

func apiPath(template string, args ...IDOrKey) requestPath {
	if len(args) == 0 {
		return requestPath{value: template}
	}
	escaped := make([]any, 0, len(args))
	for _, arg := range args {
		part, err := escapePathArg(arg)
		if err != nil {
			return requestPath{err: err}
		}
		escaped = append(escaped, part)
	}
	return requestPath{value: fmt.Sprintf(template, escaped...)}
}

func escapePathArg(arg IDOrKey) (string, error) {
	if path, ok := arg.(filePath); ok {
		segments := strings.Split(string(path), "/")
		for i, segment := range segments {
			escaped, err := escapeSegment(segment)
			if err != nil {
				return "", err
			}
			segments[i] = escaped
		}
		return strings.Join(segments, "/"), nil
	}
	value := reflect.ValueOf(arg)
	switch value.Kind() {
	case reflect.String:
		return escapeSegment(value.String())
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return strconv.FormatInt(value.Int(), 10), nil
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return strconv.FormatUint(value.Uint(), 10), nil
	default:
		return "", fmt.Errorf("backlog: expected a string key or integer ID, got %T", arg)
	}
}

func escapeSegment(segment string) (string, error) {
	if segment == "." || segment == ".." {
		return "", fmt.Errorf("backlog: dot segments are invalid in API paths")
	}
	return componentEscapes.Replace(url.QueryEscape(segment)), nil
}

func encodeForm(params any) (url.Values, error) {
	form := make(url.Values)
	switch values := params.(type) {
	case nil:
		return form, nil
	case Params:
		return form, appendParams(form, values)
	}
	value := reflect.Indirect(reflect.ValueOf(params))
	if !value.IsValid() {
		return form, nil
	}
	for i := 0; i < value.NumField(); i++ {
		key := value.Type().Field(i).Tag.Get("form")
		field := value.Field(i)
		if key == "*" {
			if err := appendParams(form, field.Interface().(Params)); err != nil {
				return nil, err
			}
		} else if err := appendForm(form, key, field); err != nil {
			return nil, err
		}
	}
	return form, nil
}

func appendParams(form url.Values, params Params) error {
	for key, value := range params {
		if err := appendForm(form, key, reflect.ValueOf(value)); err != nil {
			return err
		}
	}
	return nil
}

func appendForm(form url.Values, key string, value reflect.Value) error {
	for value.Kind() == reflect.Pointer || value.Kind() == reflect.Interface {
		value = value.Elem()
	}
	if value.Kind() == reflect.Slice || value.Kind() == reflect.Array {
		for i := 0; i < value.Len(); i++ {
			itemKey := key + "[]"
			if strings.HasPrefix(key, "customField_") {
				itemKey = key + "[" + strconv.Itoa(i) + "]"
			}
			if err := appendForm(form, itemKey, value.Index(i)); err != nil {
				return err
			}
		}
		return nil
	}
	var encoded string
	switch value.Kind() {
	case reflect.Invalid:
		return nil
	case reflect.String:
		encoded = value.String()
	case reflect.Bool:
		encoded = strconv.FormatBool(value.Bool())
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		encoded = strconv.FormatInt(value.Int(), 10)
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		encoded = strconv.FormatUint(value.Uint(), 10)
	case reflect.Float32, reflect.Float64:
		encoded = strconv.FormatFloat(value.Float(), 'f', -1, value.Type().Bits())
	default:
		return fmt.Errorf("backlog: unsupported form value for %q: %s", key, value.Type())
	}
	form.Add(key, encoded)
	return nil
}
