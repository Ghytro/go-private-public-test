package publicpkg

import "github.com/Ghytro/go-private-public-test/internal/privatepkg"

type (
	ExportedPrivateType       = privatepkg.PrivateType
	ExportedPrivateFieldType1 = privatepkg.PrivateFieldType1
	ExportedPrivateFieldType2 = privatepkg.PrivateFieldType2
)
