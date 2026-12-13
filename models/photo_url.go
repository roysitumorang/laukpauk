package models

import (
	"bytes"

	"github.com/goccy/go-json/jsontext"
	"github.com/goccy/go-json/v2"
	"github.com/roysitumorang/laukpauk/helper"
)

// Every model with a photo answers it twice: "photo" is the stored filename (what clients send back when saving) and
// "photo_url" its full URL (what clients show), from helper.PhotoURL (PHOTO_BASE_URL, else DOMAIN). Copies of a
// product's photo ("product_photo") come with "product_photo_url" the same way. The URLs are added when the model is
// written as JSON, so every response carries them, nested models included.

// writeWithURLs writes base, a copy of the model without its methods (so this doesn't run again), followed by the
// name / value pairs of fields.
func writeWithURLs(encoder *jsontext.Encoder, base any, fields ...any) error {
	object, err := json.Marshal(base)
	if err != nil {
		return err
	}
	object = bytes.TrimSpace(object)
	if len(object) < 2 || object[len(object)-1] != '}' {
		return encoder.WriteValue(jsontext.Value(object))
	}
	out := make([]byte, 0, len(object)+96*len(fields)/2)
	out = append(out, object[:len(object)-1]...)
	for i := 0; i+1 < len(fields); i += 2 {
		value, err := json.Marshal(fields[i+1])
		if err != nil {
			return err
		}
		if len(out) > 1 {
			out = append(out, ',')
		}
		out = append(out, '"')
		out = append(out, fields[i].(string)...)
		out = append(out, '"', ':')
		out = append(out, value...)
	}
	out = append(out, '}')
	return encoder.WriteValue(jsontext.Value(out))
}

// optionalPhotoURL is null for no photo.
func optionalPhotoURL(photo *string) *string {
	if photo == nil || *photo == "" {
		return nil
	}
	return new(helper.PhotoURL(*photo))
}

func (q Banner) MarshalJSONTo(encoder *jsontext.Encoder) error {
	type base Banner
	return writeWithURLs(encoder, base(q), "photo_url", helper.PhotoURL(q.Photo))
}

func (q ProductCategory) MarshalJSONTo(encoder *jsontext.Encoder) error {
	type base ProductCategory
	return writeWithURLs(encoder, base(q), "photo_url", helper.PhotoURL(q.Photo))
}

func (q Product) MarshalJSONTo(encoder *jsontext.Encoder) error {
	type base Product
	return writeWithURLs(encoder, base(q), "photo_url", helper.PhotoURL(q.Photo))
}

func (q Recipe) MarshalJSONTo(encoder *jsontext.Encoder) error {
	type base Recipe
	return writeWithURLs(encoder, base(q), "photo_url", helper.PhotoURL(q.Photo))
}

func (q Voucher) MarshalJSONTo(encoder *jsontext.Encoder) error {
	type base Voucher
	return writeWithURLs(encoder, base(q), "photo_url", helper.PhotoURL(q.Photo))
}

func (q User) MarshalJSONTo(encoder *jsontext.Encoder) error {
	type base User
	return writeWithURLs(encoder, base(q), "photo_url", helper.PhotoURL(q.Photo))
}

func (q ContentItem) MarshalJSONTo(encoder *jsontext.Encoder) error {
	type base ContentItem
	return writeWithURLs(encoder, base(q), "photo_url", optionalPhotoURL(q.Photo))
}

func (q Notification) MarshalJSONTo(encoder *jsontext.Encoder) error {
	type base Notification
	return writeWithURLs(encoder, base(q), "photo_url", optionalPhotoURL(q.Photo))
}

func (q CartItem) MarshalJSONTo(encoder *jsontext.Encoder) error {
	type base CartItem
	return writeWithURLs(encoder, base(q), "product_photo_url", helper.PhotoURL(q.ProductPhoto))
}

func (q ProductVariant) MarshalJSONTo(encoder *jsontext.Encoder) error {
	type base ProductVariant
	return writeWithURLs(encoder, base(q), "product_photo_url", helper.PhotoURL(q.ProductPhoto))
}

func (q PromotionItem) MarshalJSONTo(encoder *jsontext.Encoder) error {
	type base PromotionItem
	return writeWithURLs(encoder, base(q), "product_photo_url", helper.PhotoURL(q.ProductPhoto))
}

func (q RecipeItem) MarshalJSONTo(encoder *jsontext.Encoder) error {
	type base RecipeItem
	return writeWithURLs(encoder, base(q), "product_photo_url", helper.PhotoURL(q.ProductPhoto))
}

func (q VoucherExcludedProduct) MarshalJSONTo(encoder *jsontext.Encoder) error {
	type base VoucherExcludedProduct
	return writeWithURLs(encoder, base(q), "product_photo_url", helper.PhotoURL(q.ProductPhoto))
}

func (q TransactionItem) MarshalJSONTo(encoder *jsontext.Encoder) error {
	type base TransactionItem
	return writeWithURLs(encoder, base(q), "product_photo_url", helper.PhotoURL(q.ProductPhoto))
}

func (q Gift) MarshalJSONTo(encoder *jsontext.Encoder) error {
	type base Gift
	return writeWithURLs(encoder, base(q), "photo_url", optionalPhotoURL(q.Photo))
}

func (q Transaction) MarshalJSONTo(encoder *jsontext.Encoder) error {
	type base Transaction
	return writeWithURLs(encoder, base(q), "gift_photo_url", optionalPhotoURL(q.GiftPhoto))
}

func (q Setting) MarshalJSONTo(encoder *jsontext.Encoder) error {
	type base Setting
	return writeWithURLs(encoder, base(q), "seller_default_photo_url", helper.PhotoURL(q.SellerDefaultPhoto), "buyer_default_photo_url", helper.PhotoURL(q.BuyerDefaultPhoto), "banner_default_photo_url", helper.PhotoURL(q.BannerDefaultPhoto), "product_category_default_photo_url", helper.PhotoURL(q.ProductCategoryDefaultPhoto), "product_default_photo_url", helper.PhotoURL(q.ProductDefaultPhoto), "voucher_default_photo_url", helper.PhotoURL(q.VoucherDefaultPhoto), "recipe_default_photo_url", helper.PhotoURL(q.RecipeDefaultPhoto))
}
