package main

import (
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

// go test -v homework_test.go

type Person struct {
	Name    string `properties:"name"`
	Address string `properties:"address,omitempty"`
	Age     int    `properties:"age"`
	Married bool   `properties:"married"`
}

func Serialize(person Person) string {
	result := strings.Builder{}

	// Получаем метаинформацию о структуре через рефлексию
	v := reflect.ValueOf(person)
	t := v.Type()

	for i := 0; i < v.NumField(); i++ {
		// Используем универсальный метод преобразования значения в строку
		value := getStringFieldValue(v.Field(i))

		tags := t.Field(i).Tag.Get("properties")

		// Если значение поля пустое и нужно такое поле пропускать, то не включаем его в результат
		if value == "" && strings.Contains(tags, "omitempty") {
			continue
		}

		// Пробуем взять имя поля из тэга. Если нет, то берем оригинальное
		jsonName := strings.Split(tags, ",")[0]
		if jsonName == "" {
			jsonName = t.Field(i).Name
		}

		// Собственно включаем имя поля и его значение в результат
		result.WriteString(jsonName + "=" + value)

		// Перевод строки добавляем для всех строк, кроме последеней
		if i < v.NumField()-1 {
			result.WriteString("\n")
		}
	}

	return result.String()
}

// Функция преобразования значения поля структуры в строку
func getStringFieldValue(field reflect.Value) string {
	var result string

	switch field.Type().Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		result = fmt.Sprint(field.Int())
	case reflect.Float32, reflect.Float64:
		result = fmt.Sprint(field.Float())
	case reflect.Bool:
		result = fmt.Sprint(field.Bool())
	case reflect.String:
		result = field.String()
	case reflect.Struct:
		result = fmt.Sprintf("%v", result)
	default:
		result = "undefined"
	}

	return result
}

func TestSerialization(t *testing.T) {
	tests := map[string]struct {
		person Person
		result string
	}{
		"test case with empty fields": {
			result: "name=\nage=0\nmarried=false",
		},
		"test case with fields": {
			person: Person{
				Name:    "John Doe",
				Age:     30,
				Married: true,
			},
			result: "name=John Doe\nage=30\nmarried=true",
		},
		"test case with omitempty field": {
			person: Person{
				Name:    "John Doe",
				Age:     30,
				Married: true,
				Address: "Paris",
			},
			result: "name=John Doe\naddress=Paris\nage=30\nmarried=true",
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			result := Serialize(test.person)
			assert.Equal(t, test.result, result)
		})
	}
}
