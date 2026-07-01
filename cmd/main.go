package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log/slog"
	"msi-product-scraper/internal/config"
	"msi-product-scraper/internal/entity"
	request "msi-product-scraper/pkg/service/colly"
	"regexp"
	"strings"
	"time"

	"github.com/PuerkitoBio/goquery"
	"github.com/gocolly/colly"
)

type ScriptData struct {
	Currency string  `json:"currency"`
	Value    float64 `json:"value"`
	Items    []struct {
		ID            string  `json:"id"`
		Name          string  `json:"name"`
		Discount      int     `json:"discount"`
		ItemCategory  string  `json:"item_category"`
		ItemCategory2 string  `json:"item_category2"`
		ItemCategory3 string  `json:"item_category3"`
		ItemListID    string  `json:"item_list_id"`
		ItemListName  string  `json:"item_list_name"`
		Index         int     `json:"index"`
		Price         float64 `json:"price"`
		Quantity      int     `json:"quantity"`
	} `json:"items"`
}

func main() {
	conf := config.NewConfig()
	var data entity.Data

	onResponse := func(r *colly.Response) {
		doc, err := goquery.NewDocumentFromReader(bytes.NewReader(r.Body))
		if err != nil {
			slog.Info("Error parsing raw data url, error: ", err.Error())
			return
		}
		data.URL = conf.Url

		doc.Find("script").Each(func(i int, s *goquery.Selection) {
			scriptText := s.Text()

			res := strings.Split(scriptText, "gtag(\"event\", \"view_item\", ")
			if len(res) == 2 {
				res = strings.Split(res[1], ");")
				jsonData := strings.ReplaceAll(res[0], "};\n", "}")
				var d ScriptData
				err := json.Unmarshal([]byte(jsonData), &d)
				if err != nil {
					slog.Info("Error unmarshal data url error: ", err.Error())
					return
				}

				data.ItemID = strings.ReplaceAll(d.Items[0].ID, "SKU_", "")
				data.Title = d.Items[0].Name
				data.Price = d.Items[0].Price
				data.SalePrice = d.Items[0].Discount
			}
		})

		title := doc.Find("title")
		parts := strings.Split(title.Text(), " ")
		if len(parts) == 0 {
			panic("no title found")
		}
		data.Brand = parts[0]

		var categories []entity.Category
		productCategory := ""
		doc.Find(".breadcrumb li a").Each(func(i int, s *goquery.Selection) {
			categories = append(categories, entity.Category{
				Name: s.Text(),
				URL:  s.AttrOr("href", ""),
			})

			split := ""
			if productCategory != "" {
				split = " > "
			}
			productCategory += split + s.Text()
		})

		data.ProductCategory = productCategory
		data.CategoryTree = categories

		description := doc.Find("#description-list")
		data.Description = description.Text()

		parent := doc.Find(".product-title").Parent()
		availability := parent.Children().Last()

		data.Availability = availability.Text()

		img := doc.Find("#imagePopup")
		data.ImageURL = img.AttrOr("href", "")

		var images []string
		doc.Find(".container-fluid product-detail .px-md-3.px-0 .mx-lg-0 > div img").Each(func(i int, s *goquery.Selection) {
			images = append(images, s.AttrOr("src", ""))
		})

		data.AdditionalImageUrls = images

		var specs []entity.Specification
		doc.Find(".table.table-borderless").Each(func(i int, s *goquery.Selection) {
			s.Find("tr").Each(func(i int, s *goquery.Selection) {
				th := s.Find("th")
				td := s.Find("td")
				specs = append(specs, entity.Specification{
					Name:  th.Text(),
					Value: td.Text(),
				})

				if th.Text() == "Manufacturer Number" {
					data.Mpn = td.Text()
				}
			})
		})

		data.Specs = specs

		data.Gtin = nil

		now := time.Now().UTC()

		data.ScrapedAt = now.Format(time.RFC3339)

		onRequest := func(r *colly.Response) {
			doc, err := goquery.NewDocumentFromReader(bytes.NewReader(r.Body))
			if err != nil {
				slog.Info("Error parsing raw data url, error: ", err.Error())
				return
			}

			rating := doc.Find("#average-rating-info")
			fmt.Println(rating.Text())
			rat := strings.Split(strings.TrimSpace(rating.Text()), " ")
			if len(rat) > 0 {
				data.StarRating = rat[0]

				re := regexp.MustCompile(`\((\d+)\)`)

				match := re.FindStringSubmatch(rat[1])
				if len(match) > 1 {
					data.ReviewCount = match[1]
				}
			}

		}
		fmt.Println(fmt.Sprintf(conf.ReviewUrl, data.ItemID))
		request.NewRequest(fmt.Sprintf(conf.ReviewUrl, data.ItemID), onRequest)

		jsonBytes, err := json.MarshalIndent(data, "", "  ")
		if err != nil {
			panic(err)
		}

		fmt.Println(string(jsonBytes))
	}

	request.NewRequest(conf.Url, onResponse)
}
