package filepathx

import (
	"testing"

	"github.com/google/go-cmp/cmp"
)

func TestGetFilenameWithoutExt(t *testing.T) {
	type TestCase struct {
		Filename string
		Expected string
	}
	testCases := []TestCase{
		{
			Filename: "foo/bar/1234.txt",
			Expected: "foo/bar/1234",
		},
		{
			Filename: "foo/bar/1234",
			Expected: "foo/bar/1234",
		},
	}

	for i, testCase := range testCases {
		actual := GetFilenameWithoutExt(testCase.Filename)
		if diff := cmp.Diff(testCase.Expected, actual); diff != "" {
			t.Errorf("GetFilenameWithoutExt [%d] result mismatch (-expected +actual):\n%s", i, diff)
		}
	}
}

func TestReplaceExt(t *testing.T) {
	type TestCase struct {
		Filename string
		Ext      string
		Expected string
	}
	testCases := []TestCase{
		{
			Filename: "foo/bar/1234.txt",
			Ext:      ".pdf",
			Expected: "foo/bar/1234.pdf",
		},
		{
			Filename: "foo/bar/1234",
			Ext:      ".zip",
			Expected: "foo/bar/1234.zip",
		},
	}

	for i, testCase := range testCases {
		actual := ReplaceExt(testCase.Filename, testCase.Ext)
		if diff := cmp.Diff(testCase.Expected, actual); diff != "" {
			t.Errorf("ReplaceExt [%d] result mismatch (-expected +actual):\n%s", i, diff)
		}
	}
}
