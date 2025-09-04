/*
Copyright © 2025 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"encoding/json"
	"errors"
	"io"
	"log"
	"os"
	"text/template"

	"github.com/spf13/cobra"
)

var (
	inputData        = ""
	templateFilePath = ""
	outputFile       = ""
)

// genCmd represents the gen command
var genCmd = &cobra.Command{
	Use:     "gen",
	Short:   "Generate a file using a Go template and JSON data",
	Long:    `Processes a JSON input to execute a Go template and generate the output file.`,
	Example: "cgen gen --input-data='$(shell cat ./test_data/config.json)' --template-file ./test_data/config.tmpl --output-file ./test_data/output.file",
	Run: func(cmd *cobra.Command, args []string) {
		if inputData == "" {
			cmd.Help()
			log.Fatal("input data is empty")
		}
		if templateFilePath == "" {
			cmd.Help()
			log.Fatal("template file path is empty")
		}
		if outputFile == "" {
			cmd.Help()
			log.Fatal("output file path is empty")
		}
		var data map[string]any
		err := json.Unmarshal([]byte(inputData), &data)
		if err != nil {
			log.Fatalf("error parsing the json input fot the template, error: %v", err)
			return
		}
		f, err := os.Open(templateFilePath)
		if err != nil {
			log.Fatalf("error openning the template file :%v", err)
		}
		defer f.Close()
		foutput, err := os.Create(outputFile)
		if err != nil {
			if errors.Is(err, os.ErrExist) {
				err := os.Remove(outputFile)
				if err != nil {
					log.Fatal("error removing the old file: error %w", err)
				}
				foutput, err = os.Create(outputFile)
				if err != nil {
					log.Fatal("error recreating the new file: error %w", err)
				}
			}
		}
		defer foutput.Close()
		templateFileData, err := io.ReadAll(f)
		if err != nil {
			log.Fatal("error reading the template file data, error: %w", err)
		}
		tmp, err := template.New("protoTemplate").Parse(string(templateFileData))
		if err != nil {
			log.Fatal("error creating the template file: %w", err)
		}
		err = tmp.Execute(foutput, data)
		if err != nil {
			log.Fatal("error executing the template into the outputfile: %w", err)
		}
	},
}

func init() {
	rootCmd.AddCommand(genCmd)

	genCmd.PersistentFlags().StringVar(&inputData, "input-data", "", "Json body with the data for the template")
	genCmd.PersistentFlags().StringVar(&templateFilePath, "template-file", "", "Template file to execute")
	genCmd.PersistentFlags().StringVar(&outputFile, "output-file", "", "Output file where storage the parsed template")

}
