package terminal

import (
	"math"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
)

var currentLineForWritingTestCases = []struct {
	name     string
	input    string
	want     []string
	maxlines int
}{
	{
		name: "Test no index out of range panic",
		input: "\n",
		want: []string{"&nbsp;\n"},
		maxlines: 1,
	},
	{
		name: "Test scroll out first line",
		input: "a\n",
		want: []string{"a\n"},
		maxlines: 1,
	},
	{
		name: "Test scroll out several lines",
		input: "a\nb\nc\nd",
		want: []string{"a\n", "b\n"},
		maxlines: 2,
	},
	{
		name: "Test cursor past the end then line change",
		input: "\nabcdefghijklmnopqrstuvwxyz1234567890_-=.abcdefghijklmnopqrstuvwxyz1234567890_-=.abcdefghijklmnopqrstuvwxyz1234567890_-=.abcdefghijklmnopqrstuvwxyz1234567890_-=.\x1b[Aa\n\n\n",
		want: []string{
			"                                                                                                                                                               a\n",
			"abcdefghijklmnopqrstuvwxyz1234567890_-=.abcdefghijklmnopqrstuvwxyz1234567890_-=.abcdefghijklmnopqrstuvwxyz1234567890_-=.abcdefghijklmnopqrstuvwxyz1234567890_-=.\n",
		},
		maxlines: 2,
	},
}

func TestCurrentLineForWriting(t *testing.T) {
	for _, test := range currentLineForWritingTestCases {
		t.Run(test.name, func(t *testing.T) {
			s, err := NewScreen(WithMaxSize(0, test.maxlines))
			if err != nil {
				t.Fatalf("NewScreen(WithMaxSize(0, %d)) error: %s", test.maxlines, err)
			}
			got := []string{}
			s.ScrollOutFunc = func(line string) { got = append(got, line) }
			_ = s.currentLineForWriting()
			_, err = s.Write([]byte(test.input))
			if err != nil {
				t.Errorf("Failure for '%s':\nScreen.Write returned an error: %s", test.name, err)
			}
			_ = s.currentLineForWriting()

			if diff := cmp.Diff(got, test.want); diff != "" {
				t.Errorf("scrolledOutFunc sequence of parameters diff (-got +want):\n%s", diff)
			}
		})
	}
}

var screenWriteTestCases = []struct{
	name string
	input []string
	want []screenLine
	opts []ScreenOption
} {
	{
		name: "Test leading whitespace with no newline",
		input: []string{
			" a",
		},
		want: []screenLine {
			{
				newline: false,
				nodes: []node{
					{
						blob: ' ',
					},
					{
						blob: 'a',
					},
				},
			},
		},
	},
	{
		name: "Test whitespace with no newline",
		input: []string{
			" ",
		},
		want: []screenLine {
			{
				newline: false,
				nodes: []node{
					{
						blob: ' ',
					},
				},
			},
		},
	},
	{
		name: "Test trailing whitespace with no newline",
		input: []string{
			"a ",
		},
		want: []screenLine {
			{
				newline: false,
				nodes: []node{
					{
						blob: 'a',
					},
					{
						blob: ' ',
					},
				},
			},
		},
	},
	{
		name: "Test surrounding whitespace with no newline",
		input: []string{
			" a ",
		},
		want: []screenLine {
			{
				newline: false,
				nodes: []node{
					{
						blob: ' ',
					},
					{
						blob: 'a',
					},
					{
						blob: ' ',
					},
				},
			},
		},
	},
	{
		name: "Test leading newline",
		input: []string{
			"\n1234",
		},
		want: []screenLine {
			{
				newline: true,
				nodes: make([]node, 0),
			},
			{
				newline: false,
				nodes: []node{
					{
						blob: '1',
					},
					{
						blob: '2',
					},
					{
						blob: '3',
					},
					{
						blob: '4',
					},
				},
			},
		},
	},
	{
		name: "Test double newline",
		input: []string{
			"\n\n12\n\n34\n",
		},
		want: []screenLine {
			{
				newline: true,
				nodes: make([]node, 0),
			},
			{
				newline: true,
				nodes: make([]node, 0),
			},
			{
				newline: true,
				nodes: []node{
					{
						blob: '1',
					},
					{
						blob: '2',
					},
				},
			},
			{
				newline: true,
				nodes: make([]node, 0),
			},
			{
				newline: true,
				nodes: []node{
					{
						blob: '3',
					},
					{
						blob: '4',
					},
				},
			},
			{
				newline: false,
				nodes: make([]node, 0),
			},
		},
	},
}

func TestScreenWrite(t *testing.T) {
	diffOpt := cmp.AllowUnexported(*new(screenLine), *new(node))
	for _, tc := range screenWriteTestCases {
		t.Run(tc.name, func(t *testing.T) {
			s, err := NewScreen()
			if err != nil {
				t.Errorf("NewScreen returned an error: %s", err)
			}
			for _, b := range tc.input {
				_, err := s.Write([]byte(b))
				if err != nil {
					t.Errorf("screen.Write returned an error: %s", err)
				}
			}
			if diff := cmp.Diff(s.screen, tc.want, diffOpt); diff != "" {
				t.Errorf(
					"(-got +want):\n%s",
					diff,
				)
			}
		})
	}
}

var scrollOutTestCases = []struct{
	name string
	input []string
	wantScrollOut string
	wantWindow []screenLine
	opts []ScreenOption
} {
	{
		name: "Test single blank line",
		input: []string{
			"\n",
		},
		wantScrollOut: "",
		wantWindow: []screenLine {
			{
				newline: true,
				nodes: make([]node, 0),
			},
			{
				newline: false,
				nodes: make([]node, 0),
			},
		},
	},
	{
		name: "Test two blank lines",
		input: []string{
			"\n\n",
		},
		wantScrollOut: "",
		wantWindow: []screenLine {
			{
				newline: true,
				nodes: make([]node, 0),
			},
			{
				newline: true,
				nodes: make([]node, 0),
			},
			{
				newline: false,
				nodes: make([]node, 0),
			},
		},
	},
	{
		name: "Test leading newline",
		input: []string{
			"\n123456789",
		},
		wantScrollOut: "",
		wantWindow: []screenLine {
			{
				newline: true,
				nodes: make([]node, 0),
			},
			{
				newline: false,
				nodes: []node{
					{
						blob: '1',
					},
					{
						blob: '2',
					},
					{
						blob: '3',
					},
					{
						blob: '4',
					},
				},
			},
			{
				newline: false,
				nodes: []node{
					{
						blob: '5',
					},
					{
						blob: '6',
					},
					{
						blob: '7',
					},
					{
						blob: '8',
					},
				},
			},
			{
				newline: false,
				nodes: []node{
					{
						blob: '9',
					},
				},
			},
		},
	},
	{
		name: "Test leading newline scrolls out",
		input: []string{
			"\n123456789\n",
		},
		wantScrollOut: "\n",
		wantWindow: []screenLine {
			{
				newline: false,
				nodes: []node{
					{
						blob: '1',
					},
					{
						blob: '2',
					},
					{
						blob: '3',
					},
					{
						blob: '4',
					},
				},
			},
			{
				newline: false,
				nodes: []node{
					{
						blob: '5',
					},
					{
						blob: '6',
					},
					{
						blob: '7',
					},
					{
						blob: '8',
					},
				},
			},
			{
				newline: true,
				nodes: []node{
					{
						blob: '9',
					},
				},
			},
			{
				newline: false,
				nodes: make([]node, 0),
			},
		},
	},
	{
		name: "Test content on final line doesn't scroll out content",
		input: []string{
			"\n123456789\nabc",
		},
		wantScrollOut: "\n",
		wantWindow: []screenLine {
			{
				newline: false,
				nodes: []node{
					{
						blob: '1',
					},
					{
						blob: '2',
					},
					{
						blob: '3',
					},
					{
						blob: '4',
					},
				},
			},
			{
				newline: false,
				nodes: []node{
					{
						blob: '5',
					},
					{
						blob: '6',
					},
					{
						blob: '7',
					},
					{
						blob: '8',
					},
				},
			},
			{
				newline: true,
				nodes: []node{
					{
						blob: '9',
					},
				},
			},
			{
				newline: false,
				nodes: []node{
					{
						blob: 'a',
					},
					{
						blob: 'b',
					},
					{
						blob: 'c',
					},
				},
			},
		},
	},
	{
		name: "Test scroll out long line",
		input: []string{
			"\n123456789\nabc\ndef",
		},
		wantScrollOut: "\n1234",
		wantWindow: []screenLine {
			{
				newline: false,
				nodes: []node{
					{
						blob: '5',
					},
					{
						blob: '6',
					},
					{
						blob: '7',
					},
					{
						blob: '8',
					},
				},
			},
			{
				newline: true,
				nodes: []node{
					{
						blob: '9',
					},
				},
			},
			{
				newline: true,
				nodes: []node{
					{
						blob: 'a',
					},
					{
						blob: 'b',
					},
					{
						blob: 'c',
					},
				},
			},
			{
				newline: false,
				nodes: []node{
					{
						blob: 'd',
					},
					{
						blob: 'e',
					},
					{
						blob: 'f',
					},
				},
			},
		},
	},
	{
		name: "Test scroll out too long line",
		input: []string{
			"abcdefghijklmnopq\n0123",
		},
		wantScrollOut: "abcdefgh",
		wantWindow: []screenLine {
			{
				newline: false,
				nodes: []node{
					{
						blob: 'i',
					},
					{
						blob: 'j',
					},
					{
						blob: 'k',
					},
					{
						blob: 'l',
					},
				},
			},
			{
				newline: false,
				nodes: []node{
					{
						blob: 'm',
					},
					{
						blob: 'n',
					},
					{
						blob: 'o',
					},
					{
						blob: 'p',
					},
				},
			},
			{
				newline: true,
				nodes: []node{
					{
						blob: 'q',
					},
				},
			},
			{
				newline: false,
				nodes: []node{
					{
						blob: '0',
					},
					{
						blob: '1',
					},
					{
						blob: '2',
					},
					{
						blob: '3',
					},
				},
			},
		},
	},
	{
		name: "Test scroll out much too long line",
		input: []string{
			"abcdefghijklmnopqrstuvwxyz\n0123",
		},
		wantScrollOut: "abcdefghijklmnop",
		wantWindow: []screenLine {
			{
				newline: false,
				nodes: []node{
					{
						blob: 'q',
					},
					{
						blob: 'r',
					},
					{
						blob: 's',
					},
					{
						blob: 't',
					},
				},
			},
			{
				newline: false,
				nodes: []node{
					{
						blob: 'u',
					},
					{
						blob: 'v',
					},
					{
						blob: 'w',
					},
					{
						blob: 'x',
					},
				},
			},
			{
				newline: true,
				nodes: []node{
					{
						blob: 'y',
					},
					{
						blob: 'z',
					},
				},
			},
			{
				newline: false,
				nodes: []node{
					{
						blob: '0',
					},
					{
						blob: '1',
					},
					{
						blob: '2',
					},
					{
						blob: '3',
					},
				},
			},
		},
	},
	{
		name: "Test clear full window and write",
		input: []string{
			"abcdefghijklmnop\x1b[2J\x1b[;H012",
		},
		wantScrollOut: "",
		wantWindow: []screenLine {
			{
				newline: true,
				nodes: []node{
					{
						blob: '0',
					},
					{
						blob: '1',
					},
					{
						blob: '2',
					},
				},
			},
			{
				newline: true,
				nodes: make([]node, 0),
			},
			{
				newline: true,
				nodes: make([]node, 0),
			},
			{
				newline: false,
				nodes: make([]node, 0),
			},
		},
	},
	{
		name: "Test clear partial window and write",
		input: []string{
			"abcdef\x1b[2J\x1b[;H012",
		},
		wantScrollOut: "",
		wantWindow: []screenLine {
			{
				newline: true,
				nodes: []node{
					{
						blob: '0',
					},
					{
						blob: '1',
					},
					{
						blob: '2',
					},
				},
			},
			{
				newline: false,
				nodes: make([]node, 0),
			},
		},
	},
}

func TestScrollout(t *testing.T) {
	diffOpt := cmp.AllowUnexported(*new(screenLine), *new(node))
	sizeOpt := WithMaxSize(4, 4)

	for _, tc := range scrollOutTestCases {
		t.Run(tc.name, func(t *testing.T) {
			s, err := NewScreen(sizeOpt, WithRenderer(&ANSIRenderer{}), WithRealWindow())
			sb := strings.Builder{}
			s.ScrollOutFunc = func(line string) {
				sb.Write([]byte(line))
				t.Logf("Scrollout called with line:\n---------\n%s\n----------\n", line)
			} 
			if err != nil {
				t.Errorf("NewScreen returned an error: %s", err)
			}
			for _, b := range tc.input {
				_, err := s.Write([]byte(b))
				if err != nil {
					t.Errorf("screen.Write returned an error: %s", err)
				}
			}
			if diff := cmp.Diff(s.screen, tc.wantWindow, diffOpt); diff != "" {
				renderedActual, _ := s.AsANSI()
				e, err := NewScreen(sizeOpt, WithRenderer(&ANSIRenderer{}))
				if err != nil {
					t.Errorf("NewScreen returned an error: %s", err)
				}
				e.screen = tc.wantWindow
				renderedExpected, _ := e.AsANSI()
				t.Errorf(
					"window (-got +want):\n%s\nrendered actual:\n----------\n%s\n----------\nrendered expected:\n----------\n%s\n----------\n",
					diff,
					renderedActual,
					renderedExpected,
				)
			}
			if diff := cmp.Diff(sb.String(), tc.wantScrollOut, diffOpt); diff != "" {
				t.Errorf(
					"scrollout (-got +want):\n%s",
					diff,
				)
			}
		})
	}
}

var UnlimitedWindowTestCases = []struct{
	name string
	input []string
	wantWindow []screenLine
	opts []ScreenOption
} {
	{
		name: "Test single blank line",
		input: []string{
			"\n",
		},
		wantWindow: []screenLine {
			{
				newline: true,
				nodes: make([]node, 0),
			},
			{
				newline: false,
				nodes: make([]node, 0),
			},
		},
	},
	{
		name: "Test two blank lines",
		input: []string{
			"\n\n",
		},
		wantWindow: []screenLine {
			{
				newline: true,
				nodes: make([]node, 0),
			},
			{
				newline: true,
				nodes: make([]node, 0),
			},
			{
				newline: false,
				nodes: make([]node, 0),
			},
		},
	},
	{
		name: "Test two blank lines surrounding text",
		input: []string{
			"\nabc\n",
		},
		wantWindow: []screenLine {
			{
				newline: true,
				nodes: make([]node, 0),
			},
			{
				newline: true,
				nodes: []node{
					{
						blob: 'a',
					},
					{
						blob: 'b',
					},
					{
						blob: 'c',
					},
				},
			},
			{
				newline: false,
				nodes: make([]node, 0),
			},
		},
	},
	{
		name: "Test leading whitespace with no newline",
		input: []string{
			" a",
		},
		wantWindow: []screenLine {
			{
				newline: false,
				nodes: []node{
					{
						blob: ' ',
					},
					{
						blob: 'a',
					},
				},
			},
		},
	},
	{
		name: "Test whitespace with no newline",
		input: []string{
			" ",
		},
		wantWindow: []screenLine {
			{
				newline: false,
				nodes: []node{
					{
						blob: ' ',
					},
				},
			},
		},
	},
	{
		name: "Test trailing whitespace with no newline",
		input: []string{
			"a ",
		},
		wantWindow: []screenLine {
			{
				newline: false,
				nodes: []node{
					{
						blob: 'a',
					},
					{
						blob: ' ',
					},
				},
			},
		},
	},
	{
		name: "Test surrounding whitespace with no newline",
		input: []string{
			" a ",
		},
		wantWindow: []screenLine {
			{
				newline: false,
				nodes: []node{
					{
						blob: ' ',
					},
					{
						blob: 'a',
					},
					{
						blob: ' ',
					},
				},
			},
		},
	},
}

func TestANSI_TimestampPrefixes(t *testing.T) {
	const ts = "\x1b_bk;t=1700000000000\x07"
	const prefix = "\x1b[0;90m2023-11-14T22:13:20Z \x1b[0m"

	for _, tc := range []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "untagged lines are unchanged",
			input: "hello\nworld\n",
			want:  "hello\nworld\n",
		},
		{
			name:  "tagged lines get a prefix",
			input: ts + "hello\n" + ts + "world\n",
			want:  prefix + "hello\n" + prefix + "world\n",
		},
		{
			name:  "tag mid-line applies to the whole line",
			input: "hel" + ts + "lo\n",
			want:  prefix + "hello\n",
		},
		{
			name:  "empty tagged lines get no prefix",
			input: ts + "\n" + ts + "x\n",
			want:  "\n" + prefix + "x\n",
		},
		{
			name:  "prefix is gray and styles are reapplied",
			input: "\x1b[31m" + ts + "red\n" + ts + "more\n",
			want:  prefix + "\x1b[31mred\n" + prefix + "\x1b[31mmore\n",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			// A one-line window, so all but the last line scroll out.
			s, err := NewScreen(WithSize(80, 1), WithMaxSize(80, 1), WithRealWindow(), WithRenderer(&ANSIRenderer{}))
			if err != nil {
				t.Fatal(err)
			}
			var out strings.Builder
			s.ScrollOutFunc = func(line string) { out.WriteString(line) }
			if _, err := s.Write([]byte(tc.input)); err != nil {
				t.Fatal(err)
			}
			tail, _ := s.AsANSI(s.scrollOutRenderer.(*ANSIRenderer).Style())
			if got := out.String() + tail; got != tc.want {
				t.Errorf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestUnlimitedWindowSize(t *testing.T) {
	diffOpt := cmp.AllowUnexported(*new(screenLine), *new(node))
	sizeOpt := WithMaxSize(100, 0)

	for _, tc := range UnlimitedWindowTestCases {
		t.Run(tc.name, func(t *testing.T) {
			s, err := NewScreen(sizeOpt, WithRenderer(&ANSIRenderer{}), WithRealWindow())
			if err != nil {
				t.Errorf("NewScreen returned an error: %s", err)
			}
			for _, b := range tc.input {
				_, err := s.Write([]byte(b))
				if err != nil {
					t.Errorf("screen.Write returned an error: %s", err)
				}
			}
			if diff := cmp.Diff(s.screen, tc.wantWindow, diffOpt); diff != "" {
				renderedActual, _ := s.AsANSI()
				e, err := NewScreen(sizeOpt, WithRenderer(&ANSIRenderer{}))
				if err != nil {
					t.Errorf("NewScreen returned an error: %s", err)
				}
				e.screen = tc.wantWindow
				renderedExpected, _ := e.AsANSI()
				t.Errorf(
					"window (-got +want):\n%s\nrendered actual:\n----------\n%s\n----------\nrendered expected:\n----------\n%s\n----------\n",
					diff,
					renderedActual,
					renderedExpected,
				)
			}
		})
	}
}

var WindowHeight1TestCases = []struct{
	name string
	input []string
	wantWindow []screenLine
	wantScrollOut string
	opts []ScreenOption
} {
	{
		name: "Test single blank line",
		input: []string{
			"\n",
		},
		wantScrollOut: "\n",
		wantWindow: []screenLine {
			{
				newline: false,
				nodes: make([]node, 0),
			},
		},
	},
	{
		name: "Test two blank lines",
		input: []string{
			"\n\n",
		},
		wantScrollOut: "\n\n",
		wantWindow: []screenLine {
			{
				newline: false,
				nodes: make([]node, 0),
			},
		},
	},
	{
		name: "Test two blank lines surrounding text",
		input: []string{
			"\nabc\n",
		},
		wantScrollOut: "\nabc\n",
		wantWindow: []screenLine {
			{
				newline: false,
				nodes: make([]node, 0),
			},
		},
	},
}

func TestWindowHeight1(t *testing.T) {
	diffOpt := cmp.AllowUnexported(*new(screenLine), *new(node))
	sizeOpt := WithMaxSize(100, 1)

	for _, tc := range WindowHeight1TestCases {
		t.Run(tc.name, func(t *testing.T) {
			s, err := NewScreen(sizeOpt, WithRenderer(&ANSIRenderer{}), WithRealWindow())
			if err != nil {
				t.Errorf("NewScreen returned an error: %s", err)
			}
			sb := strings.Builder{}
			s.ScrollOutFunc = func(line string) {
				sb.Write([]byte(line))
				t.Logf("Scrollout called with line:\n---------\n%s\n----------\n", line)
			} 
			for _, b := range tc.input {
				_, err := s.Write([]byte(b))
				if err != nil {
					t.Errorf("screen.Write returned an error: %s", err)
				}
			}
			if diff := cmp.Diff(s.screen, tc.wantWindow, diffOpt); diff != "" {
				renderedActual, _ := s.AsANSI()
				e, err := NewScreen(sizeOpt, WithRenderer(&ANSIRenderer{}))
				if err != nil {
					t.Errorf("NewScreen returned an error: %s", err)
				}
				e.screen = tc.wantWindow
				renderedExpected, _ := e.AsANSI()
				t.Errorf(
					"window (-got +want):\n%s\nrendered actual:\n----------\n%s\n----------\nrendered expected:\n----------\n%s\n----------\n",
					diff,
					renderedActual,
					renderedExpected,
				)
			}
			if diff := cmp.Diff(sb.String(), tc.wantScrollOut, diffOpt); diff != "" {
				t.Errorf(
					"scrollout (-got +want):\n%s",
					diff,
				)
			}
		})
	}
}

var WindowHeight2TestCases = []struct{
	name string
	input []string
	wantWindow []screenLine
	wantScrollOut string
	opts []ScreenOption
} {
	{
		name: "Test single blank line",
		input: []string{
			"\n",
		},
		wantScrollOut: "",
		wantWindow: []screenLine {
			{
				newline: true,
				nodes: make([]node, 0),
			},
			{
				newline: false,
				nodes: make([]node, 0),
			},
		},
	},
	{
		name: "Test two blank lines",
		input: []string{
			"\n\n",
		},
		wantScrollOut: "\n",
		wantWindow: []screenLine {
			{
				newline: true,
				nodes: make([]node, 0),
			},
			{
				newline: false,
				nodes: make([]node, 0),
			},
		},
	},
	{
		name: "Test two blank lines surrounding text",
		input: []string{
			"\nabc\n",
		},
		wantScrollOut: "\n",
		wantWindow: []screenLine {
			{
				newline: true,
				nodes: []node{
					{
						blob: 'a',
					},
					{
						blob: 'b',
					},
					{
						blob: 'c',
					},
				},
			},
			{
				newline: false,
				nodes: make([]node, 0),
			},
		},
	},
	{
		name: "Test default capacity functionality",
		input: []string{
			"1234567890\n",
			"\x1b[Aabc",
		},
		wantScrollOut: "",
		wantWindow: []screenLine {
			{
				newline: true,
				nodes: []node{
					{
						blob: 'a',
					},
					{
						blob: 'b',
					},
					{
						blob: 'c',
					},
					{
						blob: '4',
					},
					{
						blob: '5',
					},
					{
						blob: '6',
					},
					{
						blob: '7',
					},
					{
						blob: '8',
					},
					{
						blob: '9',
					},
					{
						blob: '0',
					},
				},
			},
			{
				newline: false,
				nodes: make([]node, 0),
			},
		},
		opts: []ScreenOption{
			WithSize(math.MaxInt, 2),
			WithDefaultColumnCapacity(5),
		},
	},
}

func TestWindowHeight2(t *testing.T) {
	diffOpt := cmp.AllowUnexported(*new(screenLine), *new(node))
	sizeOpt := WithMaxSize(100, 2)

	for _, tc := range WindowHeight2TestCases {
		t.Run(tc.name, func(t *testing.T) {
			s, err := NewScreen(sizeOpt, WithRenderer(&ANSIRenderer{}), WithRealWindow())
			if err != nil {
				t.Errorf("NewScreen returned an error: %s", err)
			}
			sb := strings.Builder{}
			s.ScrollOutFunc = func(line string) {
				sb.Write([]byte(line))
				t.Logf("Scrollout called with line:\n---------\n%s\n----------\n", line)
			} 
			for _, b := range tc.input {
				_, err := s.Write([]byte(b))
				if err != nil {
					t.Errorf("screen.Write returned an error: %s", err)
				}
			}
			if diff := cmp.Diff(s.screen, tc.wantWindow, diffOpt); diff != "" {
				renderedActual, _ := s.AsANSI()
				e, err := NewScreen(sizeOpt, WithRenderer(&ANSIRenderer{}))
				if err != nil {
					t.Errorf("NewScreen returned an error: %s", err)
				}
				e.screen = tc.wantWindow
				renderedExpected, _ := e.AsANSI()
				t.Errorf(
					"window (-got +want):\n%s\nrendered actual:\n----------\n%s\n----------\nrendered expected:\n----------\n%s\n----------\n",
					diff,
					renderedActual,
					renderedExpected,
				)
			}
			if diff := cmp.Diff(sb.String(), tc.wantScrollOut, diffOpt); diff != "" {
				t.Errorf(
					"scrollout (-got +want):\n%s",
					diff,
				)
			}
		})
	}
}
