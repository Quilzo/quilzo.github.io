// Command gen builds the pages of quilzo.github.io, the address of the guide to
// the Quilzo that ran on a server. The manual is at https://quilzo.io/manual/
// now, and each old address answers with a small page that leads to the part of
// it that fits (moved.txt). Two addresses stay as they are: they are names that
// programs write into data (kept/).
//
//	go run ./gen          build the pages
//	go run ./gen -check   build them in memory, and fail if what is committed
//	                      differs or there is a page that is not in moved.txt
//	go run ./gen -live    fail unless every new address is there. Until it is,
//	                      nobody may be sent to it: quilzo.io used to send
//	                      /manual/ here, and the two would send people round
//	                      in a circle.
package main

import (
	"bytes"
	"errors"
	"flag"
	"fmt"
	"html"
	"io"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

const (
	Old = "https://quilzo.github.io"
	New = "https://quilzo.io"
)

// Moved is one line of moved.txt.
type Moved struct{ From, To, Name string }

// Gone is whether the page was about something the new Quilzo does not have.
func (m Moved) Gone() bool { return m.Name == "gone" }

// Address is where the page sends people. quilzo.io/manual/ used to be a
// permanent move to this place, which a browser that has seen it remembers
// for good; with ?old it is an address no browser remembers.
func (m Moved) Address() string {
	if rest, ok := strings.CutPrefix(m.To, "/manual/"); ok {
		return New + "/manual/?old" + rest
	}
	return New + m.To
}

// kept are the addresses that stay, by the file in kept/ with their words.
var kept = map[string]string{
	"ns.html":                         "The Quilzo ActivityPub vocabulary",
	"spec--agent-governance--v1.html": "Agent governance extension for A2A, version 1",
}

func main() {
	check := flag.Bool("check", false, "build in memory and compare with what is committed")
	live := flag.Bool("live", false, "ask quilzo.io whether every new address is there")
	flag.Parse()
	if err := run(*check, *live); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(check, live bool) error {
	moved, err := read()
	if err != nil {
		return err
	}
	if live {
		return there(moved)
	}
	pages, err := build(moved)
	if err != nil {
		return err
	}
	if check {
		return compare(pages)
	}
	for name, b := range pages {
		if err := os.MkdirAll(filepath.Dir(name), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(name, b, 0o644); err != nil {
			return err
		}
	}
	fmt.Printf("wrote %d files\n", len(pages))
	return nil
}

func read() (moved []Moved, err error) {
	b, err := os.ReadFile("moved.txt")
	if err != nil {
		return nil, err
	}
	seen := map[string]bool{}
	for i, line := range strings.Split(string(b), "\n") {
		if line = strings.TrimSpace(line); line == "" || line[0] == '#' {
			continue
		}
		f := strings.Fields(line)
		if len(f) < 3 || !strings.HasPrefix(f[0], "/") || !strings.HasSuffix(f[0], "/") || !strings.HasPrefix(f[1], "/") {
			return nil, fmt.Errorf("moved.txt:%d: not an old address, a new one and a name", i+1)
		}
		if seen[f[0]] {
			return nil, fmt.Errorf("moved.txt:%d: %s is there twice", i+1, f[0])
		}
		seen[f[0]] = true
		moved = append(moved, Moved{f[0], f[1], strings.Join(f[2:], " ")})
	}
	if !seen["/"] {
		return nil, errors.New("moved.txt: the front page is not in it")
	}
	return moved, nil
}

// frame is every page. It loads nothing but its icon.
const frame = `<!doctype html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<meta name="color-scheme" content="light dark">
<title>%s</title>
%s<link rel="icon" href="/assets/mark.svg" type="image/svg+xml">
<style>
body { margin: 0; min-height: 100vh; display: grid; align-content: center; justify-items: start; gap: 1.5rem; padding: 2rem max(1.5rem, 50vw - 22rem); box-sizing: border-box; font: 1.25rem/1.55 system-ui, sans-serif; color: light-dark(#1f1f1f, #e3e3e3); background: light-dark(#f8fafd, #131314); }
h1 { margin: 0; font-size: clamp(2rem, 7vw, 3.25rem); line-height: 1.1; letter-spacing: -.03em; } p { margin: 0; }
a { color: light-dark(#0b57d0, #a8c7fa); } .go { display: inline-block; padding: .9rem 1.75rem; border-radius: 2rem; font-weight: 600; text-decoration: none; background: light-dark(#0842a0, #a8c7fa); color: light-dark(#fff, #062e6f); }
a:focus-visible { outline: 3px solid light-dark(#1f1f1f, #e3e3e3); outline-offset: 3px; }
table { border-collapse: collapse; } th, td { text-align: left; vertical-align: top; padding: .5rem 1rem .5rem 0; overflow-wrap: anywhere; } code { font-size: .9em; overflow-wrap: anywhere; } h2 { margin: 0; line-height: 1.2; }
@media (max-width: 40rem) { tr, td { display: block; padding: 0; } tr { padding: .6rem 0; } thead { display: none; } }
</style>
</head>
<body>
%s
</body>
</html>
`

func build(moved []Moved) (map[string][]byte, error) {
	out := map[string][]byte{}
	for _, m := range moved {
		at, clean := html.EscapeString(m.Address()), html.EscapeString(New+m.To)
		head := fmt.Sprintf("<link rel=\"canonical\" href=\"%s\">\n<meta http-equiv=\"refresh\" content=\"0; url=%s\">\n", clean, at)
		says, name := "The guide to Quilzo has moved to quilzo.io.", m.Name
		if m.Gone() {
			says, name = "This page was about the old Quilzo, which ran on a server and is no longer offered.", "See what Quilzo is now"
		}
		name = html.EscapeString(name)
		out[strings.TrimPrefix(m.From, "/")+"index.html"] = page(name, head,
			"<h1>"+name+"</h1>\n<p>"+says+"</p>\n<p><a class=\"go\" href=\""+at+"\">Go there</a></p>")
	}
	for file, title := range kept {
		b, err := os.ReadFile("kept/" + file)
		if err != nil {
			return nil, err
		}
		at := strings.ReplaceAll(strings.TrimSuffix(file, ".html"), "--", "/") + "/"
		if out[at+"index.html"] != nil {
			return nil, fmt.Errorf("%s is kept, and in moved.txt too", at)
		}
		out[at+"index.html"] = page(title, "<link rel=\"canonical\" href=\""+Old+"/"+at+"\">\n",
			"<h1>"+title+"</h1>\n"+strings.TrimSpace(string(b))+"\n<p>This address is a name that programs write into data, so it stays. It belongs to the old Quilzo, which ran on a server and is no longer offered. Quilzo today is at <a href=\""+New+"/\">quilzo.io</a>.</p>")
	}
	out["404.html"] = page("There is no page here", "", "<h1>There is no page here</h1>\n<p>The guide to Quilzo has moved to quilzo.io.</p>\n<p><a class=\"go\" href=\""+Moved{To: "/manual/"}.Address()+"\">Go to the manual</a></p>")
	out["robots.txt"] = []byte("User-agent: *\nAllow: /\n")
	out["llms.txt"] = []byte("# Quilzo\n\nThe guide to Quilzo has moved. Read " + New + "/llms.txt\n")
	return out, nil
}

func page(title, head, body string) []byte {
	return fmt.Appendf(nil, frame, title, head, body)
}

// compare fails on a page that is not what the list makes, and on one that is
// there and not in it.
func compare(pages map[string][]byte) error {
	var wrong []string
	for name, want := range pages {
		if got, err := os.ReadFile(name); err != nil || !bytes.Equal(got, want) {
			wrong = append(wrong, name+" is not what gen makes: run go run ./gen")
		}
	}
	err := filepath.WalkDir(".", func(name string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() && (name == ".git" || name == "kept") {
			return fs.SkipDir
		}
		if strings.HasSuffix(name, ".html") && pages[filepath.ToSlash(name)] == nil {
			wrong = append(wrong, name+" is not in moved.txt")
		}
		return nil
	})
	if err != nil {
		return err
	}
	if len(wrong) > 0 {
		slices.Sort(wrong)
		return errors.New(strings.Join(wrong, "\n"))
	}
	fmt.Printf("%d files are what gen makes\n", len(pages))
	return nil
}

// there asks for each new address once, and follows it nowhere: an address
// that leads on is not where people should be sent.
func there(moved []Moved) error {
	c := &http.Client{Timeout: 20 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	pages, wrong := map[string]string{}, []string{}
	for _, m := range moved {
		at, part, _ := strings.Cut(m.Address(), "#")
		if _, asked := pages[at]; !asked {
			res, err := c.Get(at)
			if err != nil {
				return err
			}
			b, err := io.ReadAll(io.LimitReader(res.Body, 4<<20))
			res.Body.Close()
			if err != nil {
				return err
			}
			pages[at] = string(b)
			if res.StatusCode != http.StatusOK {
				pages[at] = ""
				wrong = append(wrong, fmt.Sprintf("%s answers %s", at, res.Status))
			}
		}
		if p := pages[at]; p != "" && part != "" && !strings.Contains(p, ` id="`+part+`"`) {
			wrong = append(wrong, m.From+" leads to "+at+"#"+part+", and that part is not there")
		}
	}
	if len(wrong) > 0 {
		return errors.New("not yet: " + strings.Join(wrong, "\nnot yet: "))
	}
	fmt.Printf("every new address is there (%d pages)\n", len(pages))
	return nil
}
