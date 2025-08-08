package userInput

import "fmt"

func GetFileName() (string, string , error){
	var inputFileName string
	fmt.Print("Please enter your file name (input): ")
	_ , err := fmt.Scan(&inputFileName)
	if err != nil {
		err := fmt.Errorf("There was an error in input data !! %w" , err)
		return "" , "",err
	}


	var outputFileName string
	fmt.Print("Please enter your file name (output): ")
	_ , err = fmt.Scan(&outputFileName)
	if err != nil {
		err = fmt.Errorf("There was an error in input data !! %w" , err)
		return "" , "",err
	}

	return inputFileName , outputFileName, nil
}