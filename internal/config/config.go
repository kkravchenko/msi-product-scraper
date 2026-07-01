package config

type Config struct {
	Url       string
	ReviewUrl string
}

func NewConfig() *Config {
	return &Config{
		Url:       "https://us-store.msi.com/Motherboards/Intel-Platform-Motherboard/INTEL-Z890/MAG-Z890-TOMAHAWK-WIFI",
		ReviewUrl: "https://us-store.msi.com/index.php?route=product/product/review&product_id=%s",
	}
}
