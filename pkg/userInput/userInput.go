package userInput

import (
	"flag"
	"fmt"
)

///// Archive //////
// func GetFileName() (string, string, error) {
// 	var inputFileName string
// 	fmt.Print("Please enter your file name (input): ")
// 	_, err := fmt.Scan(&inputFileName)
// 	if err != nil {
// 		err := fmt.Errorf("There was an error in input data !! %w", err)
// 		return "", "", err
// 	}

// 	var outputFileName string
// 	fmt.Print("Please enter your file name (output): ")
// 	_, err = fmt.Scan(&outputFileName)
// 	if err != nil {
// 		err = fmt.Errorf("There was an error in input data !! %w", err)
// 		return "", "", err
// 	}

// 	return inputFileName, outputFileName, nil
// }
////////////////

func ParseFlangs() (string, string, string , error) {
	inputFile := flag.String("i", "", "Path to input file")
	outputFile := flag.String("o", "", "Path to output file")
	promAddress := flag.String("p", "", "Prometheus address")

	// Parse command-line arguments
	flag.Parse()

	// Validate required flags
	if *inputFile == "" || *outputFile == "" || *promAddress == "" {
		fmt.Println("Usage:")
		fmt.Println("  <command_name> -i <input_file> -o <output_file> -p <prom_address>")
		flag.PrintDefaults()
		err := fmt.Errorf("Error in input flags")
		return "", "", "", err
	}
	return *inputFile, *outputFile, *promAddress , nil
}
