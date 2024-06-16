package scan

import (
	"encoding/json"
	"io"
	"os"
)

func WriteScanInfoListToFile(filename string, scanInfoList []*ScanInfo) error {
	if file, err := os.Create(filename); err != nil {
		return err
	} else {
		return writeScanInfoList(file, scanInfoList)
	}
}

func PrintScanInfoList(scanInfoList []*ScanInfo) error {
	return writeScanInfoList(os.Stdout, scanInfoList)
}

func writeScanInfoList(writer io.Writer, scanInfoList []*ScanInfo) error {
	for _, scanInfo := range scanInfoList {
		if bytes, err := json.Marshal(scanInfo); err != nil {
			return err
		} else {
			if _, err = writer.Write(bytes); err != nil {
				return err
			}
			_, _ = writer.Write([]byte("\n"))
		}
	}
	return nil
}
