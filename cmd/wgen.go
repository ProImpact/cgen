/*
Copyright © 2025 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"encoding/json"
	"errors"
	"log"
	"os"
	"text/template"

	"github.com/spf13/cobra"
)

var (
	templateDir    = ""
	templateName   = ""
	outputFilePath = ""
	jsonInputData  = ""
	templatPattern = ""
)

// wgenCmd represents the wgen command
var wgenCmd = &cobra.Command{
	Use:   "wgen",
	Short: "Generate files from templates in a specified directory",
	Long:  `Generate a file using a template dir and a template name`,
	Run: func(cmd *cobra.Command, args []string) {
		if templateDir == "" {
			cmd.Help()
			log.Fatal("template dir is empty")
		}
		if templateName == "" {
			cmd.Help()
			log.Fatal("template name is empty")
		}
		if jsonInputData == "" {
			cmd.Help()
			log.Fatal("json input data is empty")
		}
		if outputFilePath == "" {
			cmd.Help()
			log.Fatal("output file path is empty")
		}
		var data map[string]any
		err := json.Unmarshal([]byte(jsonInputData), &data)
		if err != nil {
			log.Fatalf("error parsing the json input fot the template, error: %v", err)
			return
		}
		foutput, err := os.Create(outputFilePath)
		if err != nil {
			if errors.Is(err, os.ErrExist) {
				err := os.Remove(outputFilePath)
				if err != nil {
					log.Fatalf("error removing the old file: error %v", err)
				}
				foutput, err = os.Create(outputFilePath)
				if err != nil {
					log.Fatalf("error recreating the new file: error %v", err)
				}
			}
		}
		defer foutput.Close()
		tmp, err := template.ParseFS(os.DirFS(templateDir), templatPattern)
		if err != nil {
			log.Fatalf("error creating the template file: %v", err)
		}
		err = tmp.ExecuteTemplate(foutput, templateName, data)
		if err != nil {
			log.Fatalf("error executing the template into the outputfile: %v", err)
		}
	},
}

func init() {
	rootCmd.AddCommand(wgenCmd)

	wgenCmd.PersistentFlags().StringVar(&templateDir, "dir", "", "Template dir")
	wgenCmd.PersistentFlags().StringVar(&jsonInputData, "data", "", "Json body with the data for the template")
	wgenCmd.PersistentFlags().StringVar(&templateName, "template-name", "", "Template name to execute")
	wgenCmd.PersistentFlags().StringVar(&outputFilePath, "output-file", "", "Output file where storage the parsed template")
	wgenCmd.PersistentFlags().StringVar(&templatPattern, "pattern", "*.gotmpl", "Template pattern to parse")
}
