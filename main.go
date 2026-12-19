package main

import (
	"fmt"
	"html/template"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"time"
)

type entry struct {
	timestamp int64
	title     string
}

func main() {
	switch os.Args[1] {
	case "Setup":
		if err := cmdSetup(); err != nil {
			fmt.Fprintf(os.Stderr, "%v\n", err)
			os.Exit(1)
		}
		fmt.Println("Installed")
	case "new":
		if err := cmdNew(os.Args[2]); err != nil {
			fmt.Fprintf(os.Stderr, "%v\n", err)
			os.Exit(1)
		}
	case "build":
		if err := cmdBuild(); err != nil {
			fmt.Fprintf(os.Stderr, "%v\n", err)
			os.Exit(1)
		}
	default:
		fmt.Printf("Unknown")
	}
}

func cmdSetup() error {
	return os.Mkdir("/home/hironao/.blogger", 0755)
}

func cmdNew(title string) error {
	timestamp := time.Now().Unix()
	timestamp &^= 1
	name := fmt.Sprintf("/home/hironao/.blogger/articles/%x", timestamp)

	cmd := exec.Command("emacs", "-nw", name)
	cmd.Stdin  = os.Stdin; cmd.Stdout = os.Stdout; cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		return err
	}

	index, err := os.OpenFile("/home/hironao/.blogger/index", os.O_WRONLY | os.O_CREATE | os.O_APPEND, 0644)
	if err != nil {
		return err
	}
	defer index.Close()

	index.WriteString(fmt.Sprintf("%x %s\n", timestamp, title))
	return nil
}

func cmdBuild() error {
	index, err := os.ReadFile("/home/hironao/.blogger/index")
	if err != nil {
		return err
	}

	tmp := strings.Split(strings.TrimRight(string(index), "\n"), "\n")
	var entries []entry
	for _, t := range tmp {
		tf := strings.SplitN(t, " ", 2)
		ts, err := strconv.ParseInt(tf[0], 16, 64)
		if err != nil {
			return err
		}
		entries = append(entries, entry { ts, tf[1] })
	}
	
	tmpl, err := template.ParseFiles("/home/hironao/.blogger/template.html")
	if err != nil {
		return err
	}
	
	for _, e := range entries {
		if e.timestamp & 1 != 0 {
			continue
		}

		data, err := os.ReadFile(fmt.Sprintf("/home/hironao/.blogger/articles/%x", e.timestamp))
		if err != nil {
			return err
		}
		content := string(data)

		var date       time.Time = time.Unix(e.timestamp, 0)
		var paragraphs []string
		
		for _, p := range strings.Split(content, "\n\n") {
			paragraphs = append(paragraphs, p)
		}

		f, err := os.Create(fmt.Sprintf("/home/hironao/.blogger/htmls/%x.html", e.timestamp))
		if err != nil {
			return err
		}
		id := strconv.FormatInt(e.timestamp, 16)
		tmpl.Execute(f,
			map[string]any { "title": e.title, "date": date.Format("2006/01/02"), "paragraphs": paragraphs, "id": id })
	}
	return nil
}
