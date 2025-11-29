package organizer

import (
	"fmt"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"unicode"

	"github.com/ahmedthebest31/sortify/types"
)

func getCategory(ext string, categories map[string][]string) string {
	for category, extensions := range categories {
		for _, e := range extensions {
			if strings.EqualFold(ext, e) {
				return category
			}
		}
	}
	return "public" // Default category
}

func sanitizeFilename(name string, opts types.SanitizeOptions) string {
	ext := filepath.Ext(name)
	base := strings.TrimSuffix(name, ext)

	if opts.RemoveEmojis {
		base = strings.Map(func(r rune) rune {
			if unicode.IsLetter(r) || unicode.IsNumber(r) || unicode.IsSpace(r) || unicode.IsPunct(r) {
				return r
			}
			return -1
		}, base)
	}

	if opts.CollapseSpaces {
		base = strings.Join(strings.Fields(base), " ")
	}

	switch opts.NormalizeCase {
	case "lower":
		base = strings.ToLower(base)
	case "upper":
		base = strings.ToUpper(base)
	}

	return base + ext
}

func patchFilename(name string, width int, mode string) string {
	ext := filepath.Ext(name)
	base := strings.TrimSuffix(name, ext)

	re := regexp.MustCompile(`-?\d+`)
	numbers := re.FindAllString(base, -1)

	if len(numbers) > 0 {
		switch mode {
		case "first":
			firstNum := numbers[0]
			num, _ := strconv.Atoi(firstNum)
			padded := fmt.Sprintf("%0*d", width, num)
			// Replace only the first occurrence
			base = strings.Replace(base, firstNum, padded, 1)
		case "all":
			for _, numStr := range numbers {
				num, _ := strconv.Atoi(numStr)
				padded := fmt.Sprintf("%0*d", width, num)
				base = strings.Replace(base, numStr, padded, 1)
			}
		}
	}

	return base + ext
}
