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
)

func parseInput(input []byte) []byte {
	output := blackfriday.Run(input)
	body := bluemonday.UGCPolicy().SanitizeBytes(output)

	var buffer bytes.Buffer

	buffer.WriteString(header)
	buffer.Write(body)
	buffer.WriteString(footer)
	return buffer.Bytes()
}

func saveToHtml(outPutFile string, data []byte) error {
	return os.WriteFile(outPutFile, data, 0644)
}

func run(fileName string, skipPreview bool) error {
	data, err := os.ReadFile(fileName)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	html := parseInput(data)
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
	skipPreview := flag.Bool("s", false, "Skip Preview")
	flag.Parse()
	if *fileName == "" {
		flag.Usage()
		os.Exit(1)
	}
	if err := run(*fileName, *skipPreview); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
