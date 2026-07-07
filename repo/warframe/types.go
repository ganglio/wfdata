package warframe

type Manifest struct {
	Manifest []ManifestItems `json:"Manifest"`
}

type ManifestItems struct {
	UniqueName      string `json:"uniqueName"`
	TextureLocation string `json:"textureLocation"`
}

type Exported interface {
	Manifest
}
