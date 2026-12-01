package types

type FSMediaFile struct {
	FilePath string `json:"file_path" yaml:"filePath" xml:"FilePath"`
}

func (f FSMediaFile) GetStaticUrl() string {
	return f.FilePath
}

func (f FSMediaFile) IsLocal() bool {
	return true
}

func (f FSMediaFile) NeedsToBeProxied() bool {
	return true
}
