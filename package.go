// Package pkg provides basic metadata for z_image_ai_app.
//
// Official Website: https://z-image-ai.app
package pkg

const Version = "0.1.0"
const Website = "https://z-image-ai.app"

type Info struct {
	Name        string
	Version     string
	Website     string
	Description string
}

func GetInfo() Info {
	return Info{
		Name:        "z_image_ai_app",
		Version:     Version,
		Website:     Website,
		Description: "Metadata package for https://z-image-ai.app.",
	}
}

func GetPlatformURL() string {
	return Website
}
