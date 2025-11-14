package products

type Product struct {
	ID          string
	Image       string
	Title       string
	Price       float64
	Description string
}

var PRODUCTS = []Product{
	{
		ID:    "p1",
		Image: "mocha-overcoat.jpg",
		Title: "Majestic Vintage Mocha Overcoat",
		Price: 129.99,
		Description: "Channel timeless sophistication with this stunning mocha overcoat. " +
			"Crafted for the discerning gentleman who appreciates the fine blend of vintage charm and modern elegance.",
	},
	{
		ID:    "p2",
		Image: "dream-gown.jpg",
		Title: "Enchanting Blush Dream Gown",
		Price: 189.99,
		Description: "Bask in the glow of elegance with our Enchanting Blush Dream Gown. " +
			"Embody the regality of a queen with a sweet touch of pink that whispers enchantment.",
	},
	{
		ID:          "p3",
		Image:       "rain-jacket.jpg",
		Title:       "Vintage Sunshine Rain Jacket",
		Price:       49.99,
		Description: "Brace the showers in style! Our Vintage Sunshine Rain Jacket ensures you stand out, even in dull weather.",
	},
	{
		ID:          "p4",
		Image:       "merlot-suit.jpg",
		Title:       "Classic Merlot Business Suit",
		Price:       249.99,
		Description: "Step into the boardroom with unmatched confidence in our Classic Merlot Business Suit.",
	},
	{
		ID:          "p5",
		Image:       "moonlight-dress.jpg",
		Title:       "Ethereal Moonlight Evening Dress",
		Price:       159.99,
		Description: "Sweep the room off its feet in our Ethereal Moonlight Evening Dress.",
	},
	{
		ID:          "p6",
		Image:       "denim-pioneer.jpg",
		Title:       "Pioneer Rugged Denim Jacket",
		Price:       79.99,
		Description: "A tribute to adventurers — rugged, durable, and comfortable denim jacket.",
	},
}
