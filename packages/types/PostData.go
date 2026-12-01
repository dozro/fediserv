package types

type PostData struct {
	Id       PostId       `json:"id" yaml:"id" bson:"id" xml:"Id" db:"id" gorm:"primaryKey"`
	Title    string       `json:"title" xml:"Title" bson:"Title" yaml:"title" db:"title"`
	Content  string       `json:"content" xml:"Content" bson:"Content" yaml:"content" db:"content"`
	PostJSON string       `json:"post_json" yaml:"postJson" xml:"PostJson" db:"p_json"`
	Metadata PostMetadata `json:"metadata" yaml:"metadata" xml:"Metadata" db:"post_metadata" gorm:"embedded;embeddedPrefix:metadata_"`
}
