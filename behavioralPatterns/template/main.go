package main

import "fmt"

// hook interface
type dataProcessor interface {
	readData() string
	processData(data string) string
	saveData(data string)
}

// template
type processTemplate struct {
	dataProcess dataProcessor
}

func (pt *processTemplate) Execute() {
	data := pt.dataProcess.readData()
	processedData := pt.dataProcess.processData(data)
	pt.dataProcess.saveData(processedData)
}

// concrete implementation
// csv process
type csv struct {
}

func (c *csv) readData() string {
	fmt.Println("Reading csv")
	return "csv data "
}

func (c *csv) processData(data string) string {
	fmt.Println("processing data")
	return data + "is processed "
}

func (c *csv) saveData(data string) {
	fmt.Println("Saving data :", data)
}

// similarly json process
type json struct {
}

func (c *json) readData() string {
	fmt.Println("Reading csv")
	return "json data "
}

func (c *json) processData(data string) string {
	fmt.Println("processing data")
	return data + "is processed "
}

func (c *json) saveData(data string) {
	fmt.Println("Saving data :", data)
}

func main() {

	csvData := &csv{}
	jsonData := &json{}

	executeCsv := &processTemplate{dataProcess: csvData}
	executeJson := &processTemplate{dataProcess: jsonData}

	executeCsv.Execute()
	executeJson.Execute()
}
