package dbx

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"net/http"

	"github.com/borgehl/bruttice/packages/go-pkg/models"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// MaxFlyerImage is the largest flyer, in bytes. Sent as base64 it stays under the 1 MB
// that nginx and the API accept for a request.
const MaxFlyerImage = 700 * 1024

// flyerImageTypes are the images a flyer can be. Anything else, SVG included, is refused:
// the image is served from the site's own address.
var flyerImageTypes = map[string]bool{
	"image/png":  true,
	"image/jpeg": true,
	"image/gif":  true,
	"image/webp": true,
}

// newFlyer checks an image and names it. It says why it can't be used with a ConfigError.
func newFlyer(image []byte) (models.Flyer, error) {
	if len(image) > MaxFlyerImage {
		return models.Flyer{}, configErr(ConfigInvalid, "The flyer is too big (at most %d KB)", MaxFlyerImage/1024)
	}
	kind := http.DetectContentType(image)
	if !flyerImageTypes[kind] {
		return models.Flyer{}, configErr(ConfigInvalid, "The flyer has to be a PNG, JPEG, GIF or WebP file")
	}
	sum := sha256.Sum256(image)
	return models.Flyer{Hash: hex.EncodeToString(sum[:]), Image: image, ImageType: kind}, nil
}

// SaveFlyer stores an image and returns its hash. Saving the same image again changes nothing.
func (d *DatabaseClient) SaveFlyer(image []byte) (string, error) {
	flyer, err := newFlyer(image)
	if err != nil {
		return "", err
	}
	if err := d.DB.Clauses(clause.OnConflict{DoNothing: true}).Create(&flyer).Error; err != nil {
		return "", err
	}
	return flyer.Hash, nil
}

// FlyerImage is an uploaded flyer's image and its type.
func (d *DatabaseClient) FlyerImage(hash string) ([]byte, string, error) {
	var row models.Flyer
	err := d.DB.Where("hash = ?", hash).First(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, "", configErr(ConfigNotFound, "That flyer does not exist")
	}
	return row.Image, row.ImageType, err
}
