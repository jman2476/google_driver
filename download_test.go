package main

import (
	"testing"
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
		path   string
		target string
		flags  map[string]string

		expectedPath string
		expectedErr  error
	}{
		{
			path:        "/test_folder/bubbletea_gui1.gif",
			target:      "./test_resources/download_target/",
			expectedErr: nil,
		},
	}

	for _, c := range cases {
		_, err := config.downloadFile(c.path, c.target, c.flags)

		if err != nil {
			t.Errorf(
				"Fail: error does not match expected\nCase: %s %s \nExpected: %v\nActual: %v\n",
				c.path, c.target,
				c.expectedErr, err,
			)
		}
		// add test to look for the expected file

		// looks for file in target directory
	}
}
