package main

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/corbym/gocrest/is"
	"github.com/corbym/gocrest/then"
)

func TestGetSeedValueFromLogin(t *testing.T) {
	tests := []struct {
		model        string
		fileName     string
		expectedSeed string
	}{
		{
			model:        "GS305EP",
			fileName:     "login.cgi.html",
			expectedSeed: "1761741982",
		},
		{
			model:        "GS308EPP",
			fileName:     "login.cgi.html",
			expectedSeed: "1387882569",
		},
		{
			model:        "GS316EP",
			fileName:     "login.html",
			expectedSeed: "885340480",
		},
		{
			model:        "GS308E",
			fileName:     "login.cgi.html",
			expectedSeed: "667700233",
		},
	}
	for _, test := range tests {
		t.Run(test.model, func(t *testing.T) {
			html := loadTestFile(test.model, test.fileName)
			randomVal, err := findSeedValueInLoginHtml(strings.NewReader(html))

			then.AssertThat(t, randomVal, is.EqualTo(test.expectedSeed))
			then.AssertThat(t, err, is.Nil())
		})
	}
}

func TestEncryptPassword(t *testing.T) {
	val := encryptPassword("foobar", "12345678")

	then.AssertThat(t, val, is.EqualTo("d1f4394e3e212ab4f06e08c54477a237"))
}

func TestFindGambitTokenInResponseHtml(t *testing.T) {
	html := loadTestFile(string(GS316EP), "redirect.html")
	gambit := findGambitTokenInResponseHtml(strings.NewReader(html))

	then.AssertThat(t, gambit, is.EqualTo("chpbfghbcadbaamekjof"))
}

func TestGetSessionTokenForGs308e(t *testing.T) {
	resp := &http.Response{Header: http.Header{"Set-Cookie": []string{"GS108SID=abc123; path=/;HttpOnly"}}}
	token := getSessionToken(resp)

	then.AssertThat(t, token, is.EqualTo("abc123"))
}

func loadTestFile(model string, fileName string) string {
	fullFileName := filepath.Join("test-data", model, fileName)
	bytes, err := os.ReadFile(fullFileName)
	if err != nil {
		panic(err)
	}
	return string(bytes)
}
