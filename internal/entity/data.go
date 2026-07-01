package entity

type Category struct {
	Name string
	URL  string
}

type Specification struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

type Data struct {
	URL                 string          `json:"url"`
	ItemID              interface{}     `json:"item_id"`
	Title               string          `json:"title"`
	Brand               string          `json:"brand"`
	ProductCategory     string          `json:"product_category"`
	CategoryTree        []Category      `json:"category_tree"`
	Description         interface{}     `json:"description"`
	Price               float64         `json:"price"`
	SalePrice           interface{}     `json:"sale_price"`
	Availability        string          `json:"availability"`
	ImageURL            string          `json:"image_url"`
	AdditionalImageUrls []string        `json:"additional_image_urls"`
	Specs               []Specification `json:"specs"`
	StarRating          interface{}     `json:"star_rating"`
	ReviewCount         interface{}     `json:"review_count"`
	Gtin                interface{}     `json:"gtin"`
	Mpn                 interface{}     `json:"mpn"`
	ScrapedAt           string          `json:"scraped_at"`
}
