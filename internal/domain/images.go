package domain

import (
	"regexp"
	"strconv"
	"strings"
)

//nolint:gochecknoglobals
var imagePlaceholder = regexp.MustCompile(`\[Рисунок: ([^\s\]]+)(?: — ([^\]]+))?\]`)

func (i Image) IsIcon() bool {
	return strings.TrimSpace(i.Caption) == ""
}

func MarkImages(text string, images []Image) string {
	if len(images) == 0 {
		return text
	}

	byKey := make(map[string]Image, len(images))
	for _, image := range images {
		byKey[image.ImageKey] = image
	}

	return imagePlaceholder.ReplaceAllStringFunc(text, func(match string) string {
		parts := imagePlaceholder.FindStringSubmatch(match)

		image, ok := byKey[parts[1]]
		if !ok || image.IsIcon() {
			return match
		}

		return "[рисунок " + strconv.Itoa(image.ID) + ": " + image.Caption + "]"
	})
}
