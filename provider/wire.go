package provider

import (
	"bytes"
	"encoding/json"
	"fmt"
	"reflect"
	"strconv"
	"strings"
)

// The inputs of the resources name their fields in the Sensu API with a sensu tag, such as sensu:"runtime_assets". They
// cannot use json tags, as the Pulumi SDK also reads json tags, as names of Pulumi properties. A sensu tag can add
// ",computed", for a field that Sensu sets when the program does not, as normalize describes.

// sensuTag returns the name of a field in the Sensu API, and whether it has the computed option. The name is "" if the
// field is not in the API.
func sensuTag(f reflect.StructField) (name string, computed bool) {
	name, opts, _ := strings.Cut(f.Tag.Get("sensu"), ",")
	return name, opts == "computed"
}

// toWire converts a struct, or a pointer to one, to a value that encoding/json writes as the API expects. It leaves
// out the fields that are not set: nil pointers, empty slices and maps, and zero values.
func toWire(v any) any {
	out, _ := encodeWire(reflect.ValueOf(v))
	return out
}

var jsonMarshaler = reflect.TypeFor[json.Marshaler]()

// encodeWire returns the API value of v, and false if v is not set.
func encodeWire(v reflect.Value) (any, bool) {
	if v.Kind() != reflect.Pointer && v.Type().Implements(jsonMarshaler) {
		data, err := v.Interface().(json.Marshaler).MarshalJSON()
		return json.RawMessage(data), err == nil
	}
	switch v.Kind() {
	case reflect.Pointer:
		if v.IsNil() {
			return nil, false
		}
		out, _ := encodeWire(v.Elem())
		return out, true
	case reflect.Struct:
		fields := map[string]any{}
		encodeFields(v, fields)
		return fields, len(fields) > 0
	case reflect.Slice:
		if v.Len() == 0 {
			return nil, false
		}
		items := make([]any, v.Len())
		for i := range v.Len() {
			items[i], _ = encodeWire(v.Index(i))
		}
		return items, true
	case reflect.Map:
		return v.Interface(), v.Len() > 0
	default:
		return v.Interface(), !v.IsZero()
	}
}

func encodeFields(v reflect.Value, fields map[string]any) {
	for i := range v.NumField() {
		f := v.Type().Field(i)
		if f.Anonymous && f.Type.Kind() == reflect.Struct {
			encodeFields(v.Field(i), fields)
			continue
		}
		name, _ := sensuTag(f)
		if name == "" || !f.IsExported() {
			continue
		}
		if value, ok := encodeWire(v.Field(i)); ok {
			fields[name] = value
		}
	}
}

// fromWire decodes JSON from the API into out, a pointer to a struct.
func fromWire(data []byte, out any) error {
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.UseNumber()
	var raw any
	if err := dec.Decode(&raw); err != nil {
		return err
	}
	return decodeWire(reflect.ValueOf(out).Elem(), raw)
}

var jsonUnmarshaler = reflect.TypeFor[json.Unmarshaler]()

func decodeWire(v reflect.Value, raw any) error {
	if raw == nil {
		return nil
	}
	if v.CanAddr() && v.Kind() != reflect.Pointer && v.Addr().Type().Implements(jsonUnmarshaler) {
		data, err := json.Marshal(raw)
		if err != nil {
			return err
		}
		return v.Addr().Interface().(json.Unmarshaler).UnmarshalJSON(data)
	}
	switch v.Kind() {
	case reflect.Pointer:
		elem := reflect.New(v.Type().Elem())
		if err := decodeWire(elem.Elem(), raw); err != nil {
			return err
		}
		v.Set(elem)
	case reflect.Struct:
		fields, ok := raw.(map[string]any)
		if !ok {
			return fmt.Errorf("expected an object, not %T", raw)
		}
		return decodeFields(v, fields)
	case reflect.Slice:
		items, ok := raw.([]any)
		if !ok {
			return fmt.Errorf("expected an array, not %T", raw)
		}
		s := reflect.MakeSlice(v.Type(), len(items), len(items))
		for i, item := range items {
			if err := decodeWire(s.Index(i), item); err != nil {
				return err
			}
		}
		v.Set(s)
	case reflect.Map:
		entries, ok := raw.(map[string]any)
		if !ok {
			return fmt.Errorf("expected an object, not %T", raw)
		}
		m := reflect.MakeMapWithSize(v.Type(), len(entries))
		for key, entry := range entries {
			value := reflect.New(v.Type().Elem()).Elem()
			if err := decodeWire(value, entry); err != nil {
				return fmt.Errorf("%s: %w", key, err)
			}
			m.SetMapIndex(reflect.ValueOf(key), value)
		}
		v.Set(m)
	default:
		return decodeScalar(v, raw)
	}
	return nil
}

func decodeFields(v reflect.Value, fields map[string]any) error {
	for i := range v.NumField() {
		f := v.Type().Field(i)
		if f.Anonymous && f.Type.Kind() == reflect.Struct {
			if err := decodeFields(v.Field(i), fields); err != nil {
				return err
			}
			continue
		}
		name, _ := sensuTag(f)
		if name == "" || !f.IsExported() {
			continue
		}
		if err := decodeWire(v.Field(i), fields[name]); err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
	}
	return nil
}

func decodeScalar(v reflect.Value, raw any) error {
	switch v.Kind() {
	case reflect.String:
		s, ok := raw.(string)
		if !ok {
			return fmt.Errorf("expected a string, not %T", raw)
		}
		v.SetString(s)
	case reflect.Bool:
		b, ok := raw.(bool)
		if !ok {
			return fmt.Errorf("expected a boolean, not %T", raw)
		}
		v.SetBool(b)
	case reflect.Int, reflect.Int64:
		n, ok := raw.(json.Number)
		if !ok {
			return fmt.Errorf("expected a number, not %T", raw)
		}
		i, err := strconv.ParseInt(n.String(), 10, 64)
		if err != nil {
			return err
		}
		v.SetInt(i)
	case reflect.Float64:
		n, ok := raw.(json.Number)
		if !ok {
			return fmt.Errorf("expected a number, not %T", raw)
		}
		f, err := n.Float64()
		if err != nil {
			return err
		}
		v.SetFloat(f)
	default:
		return fmt.Errorf("unsupported type %s", v.Type())
	}
	return nil
}
