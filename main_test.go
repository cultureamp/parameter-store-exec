package main

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParamToEnv(t *testing.T) {
	for name, expected := range map[string]string{
		"/a/b/ZERO":             "ZERO",
		"/a/b/ONE_ONE":          "ONE_ONE",
		"/a/b/two":              "TWO",
		"/a/b/three-three":      "THREE_THREE",
		"/a/b/FourFour":         "FOURFOUR",
		"/a/b/five five":        "FIVE_FIVE",
		"/a/b/Six!@#$%^&*()siX": "SIX__________SIX",
		"/a/b/c/d/seven":        "C_D_SEVEN",
		"/a/b/eight8":           "EIGHT8",
	} {
		assert.Equal(t, expected, paramToEnv(name, "/a/b"))
	}
}

func TestAppendParameterEnv(t *testing.T) {
	t.Setenv("PARAMETER_STORE_EXEC_TEST_EXISTING", "")
	t.Setenv("PARAMETER_STORE_EXEC_TEST_NEW", "")
	require.NoError(t, os.Unsetenv("PARAMETER_STORE_EXEC_TEST_NEW"))

	env := appendParameterEnv(os.Environ(), "/test", map[string]string{
		"/test/parameter-store-exec-test-existing": "do not replace",
		"/test/parameter-store-exec-test-new":      "example",
	})
	assert.Contains(t, env, "PARAMETER_STORE_EXEC_TEST_EXISTING=")
	assert.NotContains(t, env, "PARAMETER_STORE_EXEC_TEST_EXISTING=do not replace")
	assert.Contains(t, env, "PARAMETER_STORE_EXEC_TEST_NEW=example")
}

func TestArgvForExec(t *testing.T) {
	argv, err := argvForExec([]string{"parameter-store-exec", "echo", "hello"})
	require.NoError(t, err)
	assert.Equal(t, []string{"echo", "hello"}, argv)
}

func TestArgvForExecError(t *testing.T) {
	_, err := argvForExec([]string{"parameter-store-exec"})
	assert.Error(t, err)
}
