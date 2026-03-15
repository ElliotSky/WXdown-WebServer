package helpers

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// AssertNoError 断言没有错误
func AssertNoError(t *testing.T, err error, msgAndArgs ...interface{}) {
	require.NoError(t, err, msgAndArgs...)
}

// AssertError 断言有错误
func AssertError(t *testing.T, err error, msgAndArgs ...interface{}) {
	require.Error(t, err, msgAndArgs...)
}

// AssertEqual 断言相等
func AssertEqual(t *testing.T, expected, actual interface{}, msgAndArgs ...interface{}) {
	assert.Equal(t, expected, actual, msgAndArgs...)
}

// AssertNotNil 断言不为nil
func AssertNotNil(t *testing.T, value interface{}, msgAndArgs ...interface{}) {
	require.NotNil(t, value, msgAndArgs...)
}

// AssertNil 断言为nil
func AssertNil(t *testing.T, value interface{}, msgAndArgs ...interface{}) {
	assert.Nil(t, value, msgAndArgs...)
}

