package data

// Structure représentant une image
type Image struct {
	Src string
	Alt string
}

// Structure représentant un lieu
type Location struct {
	ID    string
	Title string
	Image Image
	Lat   float64
	Lon   float64
}

// Liste des lieux disponibles — équivalent à AVAILABLE_LOCATIONS en JS
var AVAILABLE_LOCATIONS = []Location{
	{
		ID:    "p1",
		Title: "Forest Waterfall",
		Image: Image{
			Src: "forest-waterfall.jpg",
			Alt: "A tranquil forest with a cascading waterfall amidst greenery.",
		},
		Lat: 44.5588,
		Lon: -80.344,
	},
	{
		ID:    "p2",
		Title: "Sahara Desert Dunes",
		Image: Image{
			Src: "desert-dunes.jpg",
			Alt: "Golden dunes stretching to the horizon in the Sahara Desert.",
		},
		Lat: 25.0,
		Lon: 0.0,
	},
	{
		ID:    "p3",
		Title: "Himalayan Peaks",
		Image: Image{
			Src: "majestic-mountains.jpg",
			Alt: "The sun setting behind snow-capped peaks of majestic mountains.",
		},
		Lat: 27.9881,
		Lon: 86.925,
	},
	{
		ID:    "p4",
		Title: "Caribbean Beach",
		Image: Image{
			Src: "caribbean-beach.jpg",
			Alt: "Pristine white sand and turquoise waters of a Caribbean beach.",
		},
		Lat: 18.2208,
		Lon: -66.5901,
	},
	{
		ID:    "p5",
		Title: "Ancient Grecian Ruins",
		Image: Image{
			Src: "ruins.jpg",
			Alt: "Historic ruins standing tall against the backdrop of the Grecian sky.",
		},
		Lat: 37.9715,
		Lon: 23.7257,
	},
	{
		ID:    "p6",
		Title: "Amazon Rainforest Canopy",
		Image: Image{
			Src: "rainforest.jpg",
			Alt: "Lush canopy of a rainforest, teeming with life.",
		},
		Lat: -3.4653,
		Lon: -62.2159,
	},
	{
		ID:    "p7",
		Title: "Northern Lights",
		Image: Image{
			Src: "northern-lights.jpg",
			Alt: "Dazzling display of the Northern Lights in a starry sky.",
		},
		Lat: 64.9631,
		Lon: -19.0208,
	},
	{
		ID:    "p8",
		Title: "Japanese Temple",
		Image: Image{
			Src: "japanese-temple.jpg",
			Alt: "Ancient Japanese temple surrounded by autumn foliage.",
		},
		Lat: 34.9949,
		Lon: 135.785,
	},
	{
		ID:    "p9",
		Title: "Great Barrier Reef",
		Image: Image{
			Src: "great-barrier-reef.jpg",
			Alt: "Vibrant coral formations of the Great Barrier Reef underwater.",
		},
		Lat: -18.2871,
		Lon: 147.6992,
	},
	{
		ID:    "p10",
		Title: "Parisian Streets",
		Image: Image{
			Src: "parisian-streets.jpg",
			Alt: "Charming streets of Paris with historic buildings and cafes.",
		},
		Lat: 48.8566,
		Lon: 2.3522,
	},
	{
		ID:    "p11",
		Title: "Grand Canyon",
		Image: Image{
			Src: "grand-canyon.jpg",
			Alt: "Expansive view of the deep gorges and ridges of the Grand Canyon.",
		},
		Lat: 36.1069,
		Lon: -112.1129,
	},
	{
		ID:    "p12",
		Title: "Venetian Canals",
		Image: Image{
			Src: "venetian-canals.jpg",
			Alt: "Glistening waters of the Venetian canals as gondolas glide by at sunset.",
		},
		Lat: 45.4408,
		Lon: 12.3155,
	},
	{
		ID:    "p13",
		Title: "Taj Mahal",
		Image: Image{
			Src: "taj-mahal.jpg",
			Alt: "The iconic Taj Mahal reflecting in its surrounding waters during sunrise.",
		},
		Lat: 27.1751,
		Lon: 78.0421,
	},
	{
		ID:    "p14",
		Title: "Kerala Backwaters",
		Image: Image{
			Src: "kerala-backwaters.jpg",
			Alt: "Tranquil waters and lush greenery of the Kerala backwaters.",
		},
		Lat: 9.4981,
		Lon: 76.3388,
	},
	{
		ID:    "p15",
		Title: "African Savanna",
		Image: Image{
			Src: "african-savanna.jpg",
			Alt: "Wild animals roaming freely in the vast landscapes of the African savanna.",
		},
		Lat: -2.153,
		Lon: 34.6857,
	},
	{
		ID:    "p16",
		Title: "Victoria Falls",
		Image: Image{
			Src: "victoria-falls.jpg",
			Alt: "The powerful cascade of Victoria Falls, a natural wonder between Zambia and Zimbabwe.",
		},
		Lat: -17.9243,
		Lon: 25.8572,
	},
	{
		ID:    "p17",
		Title: "Machu Picchu",
		Image: Image{
			Src: "machu-picchu.jpg",
			Alt: "The historic Incan citadel of Machu Picchu illuminated by the morning sun.",
		},
		Lat: -13.1631,
		Lon: -72.545,
	},
	{
		ID:    "p18",
		Title: "Amazon River",
		Image: Image{
			Src: "amazon-river.jpg",
			Alt: "Navigating the waters of the Amazon River, surrounded by dense rainforest.",
		},
		Lat: -3.4653,
		Lon: -58.38,
	},
}
