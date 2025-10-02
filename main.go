package main

import (
	"bytes"
	"flag"
	"fmt"
	"os"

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

func run(fileName string) error {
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
	return saveToHtml(outFileName, html)
}

func main(){
	fileName := flag.String("f", "",  "File ")
	flag.Parse()
	if *fileName == "" {
		flag.Usage()
		os.Exit(1)
	}
	if err := run(*fileName); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
