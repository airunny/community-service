package utils

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestGetObjectValueByKey(t *testing.T) {
	value := map[string]interface{}{
		"name": "golang",
		"age":  30,
		"user": map[string]interface{}{
			"name": "tom",
			"age":  20,
		},
	}

	ret, ok := GetObjectValueByKey(value, "name")
	assert.Equal(t, ok, true)
	assert.Equal(t, ret, "golang")

	ret, ok = GetObjectValueByKey(value, "age")
	assert.Equal(t, ok, true)
	assert.Equal(t, ret, 30)

	ret, ok = GetObjectValueByKey(value, "id")
	assert.Equal(t, ok, false)

	ret, ok = GetObjectValueByKey(value, "user.name")
	assert.Equal(t, ok, true)
	assert.Equal(t, ret, "tom")

	ret, ok = GetObjectValueByKey(value, "user.age")
	assert.Equal(t, ok, true)
	assert.Equal(t, ret, 20)
}
