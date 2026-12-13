package sub

import "testing"

func TestResidentialToShareLink(t *testing.T) {
	cases := map[string]string{
		"1.2.3.4:1080":              "http://1.2.3.4:1080",
		"1.2.3.4:1080:u:p":          "http://u:p@1.2.3.4:1080",
		"1.2.3.4:1080:u:p:a:ss":     "http://u:p%3Aa%3Ass@1.2.3.4:1080",
		"u:p:a:ss@1.2.3.4:1080":     "http://u:p%3Aa%3Ass@1.2.3.4:1080",
		"u:p@1.2.3.4:1080":          "http://u:p@1.2.3.4:1080",
		"socks5://u:p@1.2.3.4:1080": "",
		"1.2.3.4:99999x:u:p":        "",
		"just some text":            "",
	}
	for in, want := range cases {
		if got := ResidentialToShareLink(in); got != want {
			t.Errorf("%q => %q, want %q", in, got, want)
		}
	}
}
