package main

import (
	"fmt"
	"reflect"
	"regexp"
	"strconv"
	"strings"
)

type User struct {
	Name  string `validate:"min=3"`
	Age   int    `validate:"min=18;max=65"`
	Email string `validate:"regexp=^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\\.[a-zA-Z]{2,}$"`
}

const (
	minTag    string = "min"
	maxTag    string = "max"
	regexpTag string = "regexp"
)

func Validate(instance any) error {
	instanceType := reflect.TypeOf(instance)
	instanceValue := reflect.ValueOf(instance)

	// safely handle pointers
	if instanceType.Kind() == reflect.Ptr {
		// instanceValue.Elem() will panic if a nil pointer is passed
		if instanceValue.IsNil() {
			return fmt.Errorf("nil pointer passed")
		}
		instanceType = instanceType.Elem()
		instanceValue = instanceValue.Elem()
	}

	// NumField panics if type is not a struct
	if instanceType.Kind() != reflect.Struct {
		return fmt.Errorf("expected struct, got %s", instanceType.Kind())
	}

	/*
		N.B: Reflection respects Go visibility & mutability rules:
		- CanInterface() must be checked before calling Interface(), panics for unexported fields from other packages
		- CanAddr(): must be checked before taking address or calling Elem(), panics if not backed by a real memory location
		- CanSet() must be checked before calling Set*(), panics for non-addressable or non-exported fields
	*/

	for i := 0; i < instanceType.NumField(); i++ {
		var f reflect.StructField = instanceType.Field(i)
		var v reflect.Value = instanceValue.Field(i)
		if !v.CanInterface() {
			return fmt.Errorf("can not interface value of %s", f.Name)
		}
		value := v.Interface()
		tag := f.Tag.Get("validate")
		rules := strings.Split(tag, ";")
		for _, rule := range rules {
			tagType, tagValue, ok := strings.Cut(rule, "=")
			if !ok || tagType == "" || tagValue == "" {
				return fmt.Errorf("incorrect tag: %s", rule)
			}
			switch tagType {
			case minTag, maxTag:
				tagInt, err := strconv.Atoi(tagValue)
				if err != nil {
					return fmt.Errorf("invalid tag value %q for field %s: %v", tagValue, f.Name, err)
				}
				var comparedValue int
				switch asserted := value.(type) {
				case int:
					comparedValue = asserted
				case string:
					comparedValue = len([]rune(asserted))
				default:
					return fmt.Errorf("min and max tags may only be used for int or string values")
				}
				if tagType == minTag && comparedValue < tagInt {
					return fmt.Errorf("%s less than %d", f.Name, tagInt)
				}
				if tagType == maxTag && comparedValue > tagInt {
					return fmt.Errorf("%s greater than %d", f.Name, tagInt)
				}
			case regexpTag:
				valueString, ok := value.(string)
				if !ok {
					return fmt.Errorf("could not assert type string to %v for field %s", value, f.Name)
				}
				matched, err := regexp.Match(tagValue, []byte(valueString))
				if err != nil {
					return fmt.Errorf("failed to validate regexp: %s", tagValue)
				}
				if !matched {
					return fmt.Errorf("validation failed: %s does not match %s", f.Name, tagValue)
				}
			}
		}
	}
	return nil
}

func main() {
	tests := []struct {
		user  User
		valid bool
	}{
		// Invalid
		{User{Name: "Ив", Age: 18, Email: "test@example.com"}, false},
		{User{Name: "Иван", Age: 70, Email: "test@example.com"}, false},
		{User{Name: "Иван", Age: 35, Email: "invalid email"}, false},
		// Valid
		{User{Name: "Иван", Age: 18, Email: "test@example.com"}, true},
		{User{Name: "Иван", Age: 35, Email: "ivan@example.org"}, true},
		{User{Name: "Мария", Age: 65, Email: "maria123@example.net"}, true},
	}

	for _, tt := range tests {
		err := Validate(tt.user)
		if tt.valid {
			if err != nil {
				fmt.Printf("Unexpected validation error for %+v: %v\n", tt.user, err)
			} else {
				fmt.Printf("Valid user passed as expected: %+v\n", tt.user)
			}
		} else {
			if err != nil {
				fmt.Printf("Validation correctly failed for %+v: %v\n", tt.user, err)
			} else {
				fmt.Printf("Expected validation to fail but it passed: %+v\n", tt.user)
			}
		}
	}
}
