package scan

import (
	"github.com/librarios/librarios-go/internal/pkg/encodingx"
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
		if data, err := encodingx.MarshalJSON(scanInfo, false); err != nil {
			return err
		} else {
			if _, err = writer.Write(data); err != nil {
				return err
			}
		}
	}
	return nil
}
