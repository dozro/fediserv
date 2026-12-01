// Copyright 2026 Rye
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, you can obtain one at http://mozilla.org/MPL/2.0/.

package types

// ProfileData represents the profile information of a user.
type ProfileData struct {
	DisplayName string `json:"display_name" yaml:"displayName" xml:"DisplayName"`
	UserName    string `json:"user_name" yaml:"userName" xml:"UserName"`
	Bio         string `json:"bio" yaml:"bio" xml:"Bio"`
	// Avatar is a MediaFile that represents the user's profile picture.
	// may be empty if the user has not set a profile picture.
	Avatar MediaFile `json:"profile_pic" yaml:"profilePic" xml:"ProfilePic"`
	// Pronouns is a string that represents the user's preferred pronouns.
	// may be empty if the user has not set any pronouns.
	Pronouns string `json:"pronouns" yaml:"pronouns" xml:"Pronouns"`
}
