package types

import (
	"time"
)

type Media struct {
	Id         Id         `json:"id" yaml:"id" xml:"Id" bson:"id" gorm:"primaryKey"`
	File       *MediaFile `json:"file" yaml:"file" xml:"file" bson:"file" gorm:"foreignKey:FileId;references:Id"`
	FileId     Id         `json:"-" yaml:"-" xml:"-" bson:"media_file_id" gorm:"column:file_id"`
	AltText    string     `json:"alt_text" yaml:"altText" xml:"AltText" bson:"alt_text"`
	UploadedBy ProfileId  `json:"uploaded_by" yaml:"uploadedBy" xml:"UploadedBy" bson:"uploaded_by"`
	CreatedAt  time.Time  `json:"created_at" yaml:"created_at" xml:"CreatedAt" bson:"created_at" gorm:"autoCreateTime"`
	ModifiedAt time.Time  `json:"modified_at" yaml:"modified_at" xml:"ModifiedAt" bson:"modified_at" gorm:"autoUpdateTime"`
}
