package types

type Post struct {
	PostId   PostId        `json:"id" bson:"_id" gorm:"primaryKey"`
	Title    string        `json:"title"`
	Content  string        `json:"content"`
	PostText Text          `json:"post_text" gorm:"embedded;embeddedPrefix:text_"`
	Metadata *PostMetadata `json:"metadata" gorm:"foreignKey:PostId;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;"`
}
