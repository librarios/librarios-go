package scan

import (
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
)

func joinLines(lines []string) string {
	return strings.Join(lines, "\n")
}

func TestReadScanInfoFromText(t *testing.T) {
	type TestCase struct {
		Input    string
		Expected *ScanInfo
		Error    bool
	}
	testCases := []TestCase{
		{
			Input: joinLines([]string{
				"isbn=1234567890",
				"pubDate=2024-10-11",
				"price=15000",
			}),
			Expected: &ScanInfo{
				Book: &Book{
					ISBN10:  "1234567890",
					PubDate: "2024-10-11",
					Price:   "15000",
				},
			},
			Error: false,
		},
		{
			Input: joinLines([]string{
				"isbn=1234567890123",
				"origTitle=FooBar",
				"origPubDate=2024-01-01",
				"pubDate=2024-10-11",
				"scanPages=123",
				"price=15000",
			}),
			Expected: &ScanInfo{
				Book: &Book{
					ISBN13:  "1234567890123",
					PubDate: "2024-10-11",
					Price:   "15000",
				},
				OriginBook: &Book{
					PubDate: "2024-01-01",
					Title:   "FooBar",
				},
				Scan: &Scan{
					Pages: 123,
				},
			},
			Error: false,
		},
		{
			Input: joinLines([]string{
				"isbn=",
				"pubDate=2022",
			}),
			Expected: &ScanInfo{
				Book: &Book{
					PubDate: "2022",
				},
			},
			Error: false,
		},
	}

	for i, testCase := range testCases {
		bookInfo, err := readScanInfoFromText(testCase.Input)

		if testCase.Error != (err != nil) {
			t.Errorf("readScanInfoFromText [%d] error expected: %v, actual: %v", i, testCase.Error, err != nil)
		}
		if diff := cmp.Diff(testCase.Expected, bookInfo); diff != "" {
			t.Errorf("readScanInfoFromText [%d] scanInfo mismatch (-expected +actual):\n%s", i, diff)
		}
	}
}

func TestIsScanInfoFile(t *testing.T) {
	trueFilenames := []string{
		"foo.txt",
		"foo.TXT",
	}
	falseFilenames := []string{
		".txt",
		"txt",
		"foo",
	}

	for _, filename := range trueFilenames {
		if !isScanInfoFile(filename) {
			t.Errorf("%v expected true but false", filename)
		}
	}
	for _, filename := range falseFilenames {
		if isScanInfoFile(filename) {
			t.Errorf("%v expected false but true", filename)
		}
	}
}
