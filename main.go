package main

import (
	"bytes"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"runtime"

	"github.com/russross/blackfriday/v2"

	"github.com/microcosm-cc/bluemonday"

	"html/template"
)


const (
	header = `<!DOCTYPE html>
	<html>
	<head>
	<meta http-equiv="content-type" content="text/html; charset=utf-8">
	<title>Mark-down Preview Tool</title>
	</head>
	`

	footer = `
	<body>
	</body>
	</html>
	`

	defaultTemplate = `<!DOCTYPE html>

	<html>
	<head>
	<meta http-equiv="content-type" content="text/html; charset=utf-8">
	<title>{{ .Title }}</title>
	</head>
	<body>
	{{ .Body }}
	</body>
	</html>
	`
)

type content struct {
	Title string
	Body template.HTML
}

func parseInput(input []byte, tempFileName string) ([]byte, error) {
	output := blackfriday.Run(input)
	body := bluemonday.UGCPolicy().SanitizeBytes(output)


	var err error
	var t *template.Template

	if tempFileName != "" {
		t, err = template.ParseFiles(tempFileName)
	} else {

		t, err = template.New("mdp").Parse(defaultTemplate)
	}
	if err != nil {
		return nil, err
	}

	c := content{
		Title: "Markdown Preview Tool",
		Body: template.HTML(body),
	}
	var buffer bytes.Buffer
	if err := t.Execute(&buffer, c); err != nil {
		return nil, err
	}

	// buffer.WriteString(header)
	// buffer.Write(body)
	// buffer.WriteString(footer)
	return buffer.Bytes(), nil
}

func saveToHtml(outPutFile string, data []byte) error {
	return os.WriteFile(outPutFile, data, 0644)
}

func run(fileName string, skipPreview bool, templateName string) error {
	data, err := os.ReadFile(fileName)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	html, err := parseInput(data, templateName)
	if err != nil {
		return err
	}
	tempFile, err := os.CreateTemp("", "mdp*.html")
	if err != nil {
		return err
	}
	if err := tempFile.Close(); err != nil {
		return err
	}
	outFileName := tempFile.Name()
	fmt.Println(outFileName)
	if err :=  saveToHtml(outFileName, html); err != nil {
		return err
	}
	if skipPreview == false {
		return preview(outFileName)
	}
	return nil
}


func preview(outPutFile string) error {
	var cName string
	cPramas := []string{}

	switch runtime.GOOS {
	case "linux":
		cName =  "xdg-open"
	case "windows":
		cName = "cmd.exe"
		cPramas = []string{"/C", "start"}
	case "darwin":
		cName = "open"
	default:
		return fmt.Errorf("Operating System not supported")
	}
	cPramas = append(cPramas, outPutFile)

	// exec.Command already handles this
	// cPath, err := exec.LookPath(cName)
	// if err != nil {
	// 	return err
	// }

	return exec.Command(cName, cPramas...).Run()
}

func main(){
	fileName := flag.String("f", "",  "MockUp File Name")
	customTemplate := flag.String("t", "", "Custom Template File: expects .Title and .Body fields")
	skipPreview := flag.Bool("s", false, "Skip Preview")
	flag.Parse()
	if *fileName == "" {
		flag.Usage()
		os.Exit(1)
	}
	if err := run(*fileName, *skipPreview, *customTemplate); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
