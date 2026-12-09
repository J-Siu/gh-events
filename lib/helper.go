/*
Copyright © 2026 John, Sing Dao, Siu <john.sd.siu@gmail.com>

Permission is hereby granted, free of charge, to any person obtaining a copy
of this software and associated documentation files (the "Software"), to deal
in the Software without restriction, including without limitation the rights
to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
copies of the Software, and to permit persons to whom the Software is
furnished to do so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in
all copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN
THE SOFTWARE.
*/

package lib

import (
	"encoding/json/v2"
	"strings"
)

var (
	JsonOptions = json.JoinOptions(
		json.Deterministic(true),
		json.FormatNilMapAsNull(true),
		json.FormatNilSliceAsNull(true),
	)
)

func MatchFilter(filter []string, strAction, strPayloadAction, strType string) bool {
	return !(strAction != "" && matchSubstrings(filter, strAction) ||
		strPayloadAction != "" && matchSubstrings(filter, strPayloadAction) ||
		strType != "" && matchSubstrings(filter, strType))
}

// return true if str contain any of the substrings, case insensitive
func matchSubstrings(substrings []string, str string) bool {
	for _, s := range substrings {
		if strings.Contains(strings.ToLower(str), strings.ToLower(s)) {
			return true
		}
	}
	return false
}
