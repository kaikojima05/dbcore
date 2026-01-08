package storage

import (
	"os"
)

type Pager struct {
	File     *os.File	// ファイルハンドル
	FileSize int64	// ファイルサイズ
}

func NewPager(fileName string) (*Pager, error) {
	// ファイルを開く（ファイルが存在しなければ作成する）
	file, err := os.OpenFile(fileName, os.O_RDWR|os.O_CREATE, 0666)
	if err != nil {
		return nil, err
	}

	// ファイルの情報を取得してサイズを記録
	info, err := file.Stat()
	if err != nil {
		return nil, err
	}

	return &Pager{
		File:     file,
		FileSize: info.Size(),
	}, nil
}
