package util

import "testing"

func TestParseLocationFromStr(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "parses location value",
			input: "bruttice-loc:tulsa",
			want:  "tulsa",
		},
		{
			name:  "parses location embedded in longer string",
			input: "some text bruttice-loc:downtown more text",
			want:  "downtown",
		},
		{
			name:  "returns empty string when flag absent",
			input: "no flag here",
			want:  "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ParseLocationFromStr(tt.input)
			if got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestParseAge(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "parses age value",
			input: "bruttice-ages:18+",
			want:  "18+",
		},
		{
			name:  "parses 21+ age",
			input: "bruttice-ages:21+",
			want:  "21+",
		},
		{
			name:  "returns empty string when flag absent",
			input: "no flag here",
			want:  "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ParseAge(tt.input)
			if got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestParseTagsFromStr(t *testing.T) {
	testCases := []string{
		// last line of file
		"other chars\n" + flagTags + ":tag1:tag2",
		"other chars\n" + flagTags + ":tag1:tag2:",
		// newline after tags
		flagTags + ":tag1:tag2\n",
		flagTags + ":tag1:tag2:\n",
		// space after tags
		flagTags + ":tag1:tag2 ",
		flagTags + ":tag1:tag2: ",
	}

	var testOutput []string
	output := []string{"tag1", "tag2"}

	for _, tagStr := range testCases {
		testOutput = ParseTagsFromStr(tagStr)

		if len(testOutput) != 2 {
			t.Errorf("%s: invalid len of %d instead of 2", tagStr, len(testOutput))
		}

		if testOutput[0] != output[0] ||
			testOutput[1] != output[1] {
			t.Errorf("%s: unequal tags: %+v != %+v (expected)", tagStr, testOutput, output)
		}
	}
}

func TestParseURL(t *testing.T) {
	const link = "https://example.com/show?id=1&region=2"
	const escaped = "https://example.com/show?id=1&amp;region=2"
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{"plain", flagURL + ":" + link, link},
		{"in longer text", "Doors at 7\n" + flagURL + ":" + link + "\nmore text", link},
		{"space before the URL", flagURL + ": " + link, link},
		{"nbsp around the URL", flagURL + ":&nbsp;" + link + "&nbsp;more", link},
		{"before a br", flagURL + ":" + link + "<br>more text", link},
		{"before a closing tag", "<p>" + flagURL + ":" + link + "</p>", link},
		{"linked", flagURL + `:<a href="` + escaped + `" target="_blank">tickets</a>`, link},
		{"formatted", flagURL + ":<span><u>" + link + "</u></span>", link},
		{"ends a sentence", flagURL + ":" + link + ".", link},
		{"port", flagURL + ":http://example.com:8080/a", "http://example.com:8080/a"},
		{"flag absent", "see " + link, ""},
		{"empty flag, URL on the next line", flagURL + ":<br>" + link, ""},
		{"not http", flagURL + ":javascript:alert(1)", ""},
		{"no host", flagURL + ":https:///path", ""},
		{"flyer flag", flagFlyer + ":" + link, ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ParseURL(tt.input); got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestParseFlyer(t *testing.T) {
	input := flagURL + ":https://example.com/tickets<br>" + flagFlyer + ":https://example.com/flyer.jpg<br>"
	if got := ParseFlyer(input); got != "https://example.com/flyer.jpg" {
		t.Errorf("flyer = %q", got)
	}
	if got := ParseURL(input); got != "https://example.com/tickets" {
		t.Errorf("url = %q", got)
	}
}

func TestFlagValuesMayHaveDashes(t *testing.T) {
	tags := ParseTagsFromStr("Doors at 7\n" + flagTags + ":rock:live-music:all-ages-friendly\nmore text")
	if len(tags) != 3 || tags[0] != "rock" || tags[1] != "live-music" || tags[2] != "all-ages-friendly" {
		t.Errorf("tags = %v", tags)
	}
	if got := ParseAge(flagAge + ":all-ages "); got != "all-ages" {
		t.Errorf("age = %q", got)
	}
	if got := ParseAge(flagAge + ":21+"); got != "21+" {
		t.Errorf("age = %q", got)
	}
	if got := ParseLocationFromStr(flagLoc + ":some-place"); got != "some-place" {
		t.Errorf("location = %q", got)
	}
	// a dash that starts the next sentence is not part of the last value
	if tags := ParseTagsFromStr(flagTags + ":rock - and more"); len(tags) != 1 || tags[0] != "rock" {
		t.Errorf("tags = %v", tags)
	}
}
