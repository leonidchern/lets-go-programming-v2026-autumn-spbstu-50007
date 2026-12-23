package main

import (
	"encoding/json"
	"encoding/xml"
	"flag"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"golang.org/x/text/encoding/charmap"
	"golang.org/x/text/transform"
	"gopkg.in/yaml.v3"
)

const (
	folderMode   = 0o755
	resultMode   = 0o644
	floatBitSize = 64
)

type config struct {
	InputFile  string `yaml:"input-file"`
	OutputFile string `yaml:"output-file"`
}

type valCurs struct {
	XMLName xml.Name `xml:"ValCurs"`
	Valutes []valute `xml:"Valute"`
}

type valute struct {
	NumCode  string `xml:"NumCode"`
	CharCode string `xml:"CharCode"`
	Value    string `xml:"Value"`
}

type resultValute struct {
	NumCode  int     `json:"num_code"`
	CharCode string  `json:"char_code"`
	Value    float64 `json:"value"`
}

func loadConfig(path string) config {
	data, err := os.ReadFile(filepath.Clean(path))
	if err != nil {
		panic(err)
	}

	var cfg config

	if err := yaml.Unmarshal(data, &cfg); err != nil {
		panic(err)
	}

	if cfg.InputFile == "" || cfg.OutputFile == "" {
		panic("input-file and output-file are required")
	}

	return cfg
}

func parseXML(path string) valCurs {
	file, err := os.Open(filepath.Clean(path))
	if err != nil {
		panic(err)
	}

	defer func() {
		_ = file.Close()
	}()

	decoder := xml.NewDecoder(file)

	decoder.CharsetReader = func(_ string, input io.Reader) (io.Reader, error) {
		return transform.NewReader(input, charmap.Windows1251.NewDecoder()), nil
	}

	var data valCurs

	if err := decoder.Decode(&data); err != nil {
		panic(err)
	}

	if len(data.Valutes) == 0 {
		panic("no valutes found")
	}

	return data
}

func toResult(val valute) resultValute {
	numCode := 0

	rawNum := strings.TrimSpace(val.NumCode)
	if rawNum != "" {
		parsed, err := strconv.Atoi(rawNum)
		if err != nil {
			panic(err)
		}

		numCode = parsed
	}

	valueStr := strings.ReplaceAll(strings.TrimSpace(val.Value), ",", ".")

	value, err := strconv.ParseFloat(valueStr, floatBitSize)
	if err != nil {
		panic(err)
	}

	return resultValute{
		NumCode:  numCode,
		CharCode: strings.TrimSpace(val.CharCode),
		Value:    value,
	}
}

func process(valutes []valute) []resultValute {
	result := make([]resultValute, 0, len(valutes))

	for _, val := range valutes {
		result = append(result, toResult(val))
	}

	sort.SliceStable(result, func(i, j int) bool {
		return result[i].Value > result[j].Value
	})

	return result
}

func saveJSON(path string, data []resultValute) {
	dir := filepath.Dir(path)

	if err := os.MkdirAll(dir, folderMode); err != nil {
		panic(err)
	}

	encoded, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		panic(err)
	}

	if err := os.WriteFile(path, encoded, resultMode); err != nil {
		panic(err)
	}
}

func main() {
	configPath := flag.String("config", "config.yaml", "path to config file")
	flag.Parse()

	cfg := loadConfig(*configPath)
	data := parseXML(cfg.InputFile)
	result := process(data.Valutes)
	saveJSON(cfg.OutputFile, result)
}
