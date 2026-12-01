package main

import (
	"testing"

	"google.golang.org/api/drive/v3"
)

func TestDownloadFile(t *testing.T) {
	var config apiConfig
	err := config.setClient()
	if err != nil {
		t.Fatalf("Error setting client: %v\n", err)
	}

	err = config.setService()
	if err != nil {
		t.Fatalf("Error setting service: %v\n", err)
	}

	cases := []struct {
		input struct {
			path   string
			target string
			flags  map[string]string
		}
		expected    *drive.File
		expectedErr error
	}{}

	for _, c := range cases {
		result, err := config.downloadFile(c.input.path, c.input.target, c.input.flags)

		if err.Error() != c.expectedErr.Error() {
			t.Errorf(
				"Fail: error does not match expected\nCase: %s %s \nExpected: %v\nActual: %v\n",
				c.input.path, c.input.target,
				c.expectedErr, err,
			)
		}

		if result.Name != c.expected.Name {
			t.Errorf(
				"Fail: result name does not match expedted\nCase: %s %s\nExpected: %s\nActual: %s\n",
				c.input.path, c.input.target,
				c.expected.Name, result.Name,
			)
		}
	}
}
