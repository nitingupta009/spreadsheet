package spreadsheet

import "archive/zip"

type partFile struct {
	zf *zip.File
	w  partFileWriter
}

type partFileWriter interface {
	WriteTo(*zip.Writer) error
}

func (pf *partFile) WriteTo(zw *zip.Writer) error {
	if pf.w != nil {
		return pf.w.WriteTo(zw)
	}

	if pf.zf != nil {
		return zw.Copy(pf.zf)
	}

	return nil
}
