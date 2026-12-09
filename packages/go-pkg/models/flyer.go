package models

// Flyer is an image an admin uploaded, shown on the events added from it. Several events
// share one. Held in the database, like a sponsor's picture.
type Flyer struct {
	// Hash is the SHA-256 of the image in hex. It names the flyer in its address, so the
	// address can't be guessed and the same image is stored once.
	Hash      string `gorm:"primaryKey"`
	Image     []byte
	ImageType string
	CreatedAt int64 `gorm:"autoCreateTime"`
}
