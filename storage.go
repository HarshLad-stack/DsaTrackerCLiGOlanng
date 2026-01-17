package main

import (
	"encoding/json"
	"os"
)
const dataFile="problems.json"

func saveProblem(problems []Problem){
	data,_:=json.MarshalIndent(problems,""," ")
	os.WriteFile(dataFile,data,0644)
}
func loadProblems() []Problem{
	data,err:=os.ReadFile(dataFile)
	if err!=nil{
		return []Problem{}
	}
	var problems []Problem
	json.Unmarshal(data,&problems)
	return problems
}