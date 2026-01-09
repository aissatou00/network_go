package service

import (
   "bytes"
   "encoding/csv"
   "fmt"
   "io"
   "os"
)



func readCSVFile(filename string) ([]byte, error) {
    f, err := os.Open(filename)
    if err != nil {
        return nil, err
    }
    defer f.Close()
    data, err := io.ReadAll(f)
    if err != nil {
        return nil, err
    }
    return data, nil
}

func parseCSV(data []byte) (*csv.Reader, error) {
    reader := csv.NewReader(bytes.NewReader(data))
    return reader, nil
}

func processCSV(reader *csv.Reader) {
    for {
        record, err := reader.Read()
        if err == io.EOF {
            break
        } else if err != nil {
            fmt.Println("Error reading CSV data:", err)
            break
        }
         fmt.Println(record)
    }
}


func main() {
    data, err := readCSVFile("data/2018_01_Sites_mobiles_2G_3G_4G_France_metropolitaine_L93_ver2(3).csv")
    if err != nil {
        fmt.Println("Error reading file:", err)
        return
    }
    reader, err := parseCSV(data)
    if err != nil {
        fmt.Println("Error creating CSV reader:", err)
        return
    }
    processCSV(reader)
}