// Copyright 2026 Rye
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, you can obtain one at http://mozilla.org/MPL/2.0/.

package PostsDb

import (
	"git.gay/gofedi/fediserv/packages/types"
	"gorm.io/gorm"
)

func GetPostById(db *gorm.DB, id string) (*types.Post, error) {
	var post types.Post
	result := db.Model(&types.Post{}).Where("post_id = ?", id).First(&post)
	if result.Error != nil {
		return nil, result.Error
	}
	return &post, nil
}
