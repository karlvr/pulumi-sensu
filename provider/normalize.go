package provider

import "reflect"

// normalize changes current, which was read from Sensu, so that a refresh does not report differences for the values
// that Sensu adds for fields that old, the inputs in the Pulumi state, does not set:
//
//   - A field that old does not set, and that Sensu gives an empty value, such as false, 0, "" or [], is not set.
//   - A field that old does not set, and whose sensu tag has the computed option, is not set. Sensu sets these
//     fields, such as the time that a silence begins.
//   - A field that old sets to an empty value, and that Sensu leaves out, has the value from old.
//
// Other differences are kept, so that a refresh shows changes that were made outside of Pulumi. When old is empty, as
// for an import, normalize only removes the empty values.
func normalize(current, old any) {
	normalizeStruct(reflect.ValueOf(current).Elem(), reflect.ValueOf(old).Elem())
}

func normalizeStruct(cur, old reflect.Value) {
	t := cur.Type()
	for i := range t.NumField() {
		f := t.Field(i)
		if !f.IsExported() {
			continue
		}
		c, o := cur.Field(i), old.Field(i)
		if f.Anonymous {
			if c.Kind() == reflect.Struct {
				normalizeStruct(c, o)
			}
			continue
		}
		if _, ok := f.Tag.Lookup("pulumi"); !ok {
			continue
		}
		_, computed := sensuTag(f)
		normalizeField(c, o, computed)
	}
}

func normalizeField(cur, old reflect.Value, computed bool) {
	if isEmpty(old) {
		if computed || isEmpty(cur) {
			cur.SetZero()
			if old.Kind() == reflect.Pointer && !old.IsNil() && cur.Kind() == reflect.Pointer {
				cur.Set(old)
			}
			return
		}
		// Normalize the fields of an object that old does not have, too
		old = reflect.Zero(cur.Type())
	}
	switch cur.Kind() {
	case reflect.Pointer, reflect.Struct:
		normalizeElement(cur, old)
	case reflect.Slice:
		for i := range cur.Len() {
			o := reflect.Zero(cur.Type().Elem())
			if i < old.Len() {
				o = old.Index(i)
			}
			normalizeElement(cur.Index(i), o)
		}
	}
}

// normalizeElement normalizes cur if it is an object, or a pointer to one.
func normalizeElement(cur, old reflect.Value) {
	if cur.Kind() == reflect.Pointer {
		if cur.IsNil() || cur.Elem().Kind() != reflect.Struct {
			return
		}
		cur = cur.Elem()
		if old.IsNil() {
			old = reflect.Zero(cur.Type())
		} else {
			old = old.Elem()
		}
	}
	if cur.Kind() == reflect.Struct {
		normalizeStruct(cur, old)
	}
}

// isEmpty reports whether v has no value: nil, a pointer to an empty value, an empty slice or map, a zero value, or a
// struct whose fields are all empty.
func isEmpty(v reflect.Value) bool {
	switch v.Kind() {
	case reflect.Invalid:
		return true
	case reflect.Pointer, reflect.Interface:
		return v.IsNil() || isEmpty(v.Elem())
	case reflect.Slice, reflect.Map:
		return v.Len() == 0
	case reflect.Struct:
		for i := range v.NumField() {
			if v.Type().Field(i).IsExported() && !isEmpty(v.Field(i)) {
				return false
			}
		}
		return true
	default:
		return v.IsZero()
	}
}
