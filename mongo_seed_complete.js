// Complete MongoDB Seed Data
// Run with: mongosh bookstore mongo_seed_complete.js

// Clear existing collections (optional)
// db.book_details.deleteMany({});
// db.reviews.deleteMany({});

// ============================================
// BOOK DETAILS
// ============================================
db.book_details.insertMany([
  {
    book_id: 1,
    description: "A classic American novel set in the Jazz Age, following the mysterious millionaire Jay Gatsby and his obsession with Daisy Buchanan.",
    isbn: "978-0-7432-7356-5",
    pages: 180,
    language: "English",
    publisher: "Scribner",
    published_date: "1925-04-10",
    categories: ["Fiction", "Classic", "American Literature"],
    tags: ["jazz age", "love", "wealth", "american dream"],
    image_url: "https://example.com/images/great-gatsby.jpg",
    created_at: new Date(),
    updated_at: new Date()
  },
  {
    book_id: 2,
    description: "A powerful story of racial injustice and childhood innocence, told through the eyes of Scout Finch in the American South.",
    isbn: "978-0-06-112008-4",
    pages: 376,
    language: "English",
    publisher: "J.B. Lippincott & Co.",
    published_date: "1960-07-11",
    categories: ["Fiction", "Classic", "Coming-of-Age"],
    tags: ["racism", "justice", "southern", "childhood"],
    image_url: "https://example.com/images/mockingbird.jpg",
    created_at: new Date(),
    updated_at: new Date()
  },
  {
    book_id: 3,
    description: "A dystopian social science fiction novel about totalitarian surveillance and thought control.",
    isbn: "978-0-452-28423-4",
    pages: 328,
    language: "English",
    publisher: "Secker & Warburg",
    published_date: "1949-06-08",
    categories: ["Fiction", "Dystopian", "Science Fiction"],
    tags: ["totalitarianism", "surveillance", "dystopia", "political"],
    image_url: "https://example.com/images/1984.jpg",
    created_at: new Date(),
    updated_at: new Date()
  },
  {
    book_id: 4,
    description: "A romantic novel of manners that follows the character development of Elizabeth Bennet.",
    isbn: "978-0-14-143951-8",
    pages: 432,
    language: "English",
    publisher: "T. Egerton",
    published_date: "1813-01-28",
    categories: ["Fiction", "Romance", "Classic"],
    tags: ["romance", "society", "marriage", "british"],
    image_url: "https://example.com/images/pride-prejudice.jpg",
    created_at: new Date(),
    updated_at: new Date()
  },
  {
    book_id: 5,
    description: "A controversial novel about teenage rebellion and alienation, told from the perspective of Holden Caulfield.",
    isbn: "978-0-316-76948-0",
    pages: 234,
    language: "English",
    publisher: "Little, Brown and Company",
    published_date: "1951-07-16",
    categories: ["Fiction", "Coming-of-Age", "American Literature"],
    tags: ["teenage", "rebellion", "alienation", "new york"],
    image_url: "https://example.com/images/catcher-rye.jpg",
    created_at: new Date(),
    updated_at: new Date()
  },
  {
    book_id: 6,
    description: "A story about a group of British boys stranded on an uninhabited island and their disastrous attempt to govern themselves.",
    isbn: "978-0-571-05686-5",
    pages: 224,
    language: "English",
    publisher: "Faber and Faber",
    published_date: "1954-09-17",
    categories: ["Fiction", "Allegory", "Adventure"],
    tags: ["survival", "society", "human nature", "island"],
    image_url: "https://example.com/images/lord-flies.jpg",
    created_at: new Date(),
    updated_at: new Date()
  },
  {
    book_id: 7,
    description: "A fantasy novel about Bilbo Baggins, a hobbit who goes on an unexpected journey to help dwarves reclaim their mountain home.",
    isbn: "978-0-544-17697-5",
    pages: 310,
    language: "English",
    publisher: "George Allen & Unwin",
    published_date: "1937-09-21",
    categories: ["Fiction", "Fantasy", "Adventure"],
    tags: ["hobbit", "dwarves", "quest", "middle-earth"],
    image_url: "https://example.com/images/hobbit.jpg",
    created_at: new Date(),
    updated_at: new Date()
  },
  {
    book_id: 8,
    description: "An allegorical novella about a group of farm animals who rebel against their human farmer, hoping to create an equal society.",
    isbn: "978-0-452-28424-1",
    pages: 112,
    language: "English",
    publisher: "Secker & Warburg",
    published_date: "1945-08-17",
    categories: ["Fiction", "Allegory", "Political"],
    tags: ["allegory", "revolution", "society", "animals"],
    image_url: "https://example.com/images/animal-farm.jpg",
    created_at: new Date(),
    updated_at: new Date()
  },
  {
    book_id: 9,
    description: "A dystopian novel set in a futuristic World State where humans are genetically bred and conditioned for specific roles.",
    isbn: "978-0-06-085052-4",
    pages: 311,
    language: "English",
    publisher: "Chatto & Windus",
    published_date: "1932-01-01",
    categories: ["Fiction", "Dystopian", "Science Fiction"],
    tags: ["utopia", "genetics", "society", "control"],
    image_url: "https://example.com/images/brave-new-world.jpg",
    created_at: new Date(),
    updated_at: new Date()
  },
  {
    book_id: 10,
    description: "A dystopian novel about a future American society where books are outlawed and 'firemen' burn any that are found.",
    isbn: "978-0-7432-4722-1",
    pages: 256,
    language: "English",
    publisher: "Ballantine Books",
    published_date: "1953-10-19",
    categories: ["Fiction", "Dystopian", "Science Fiction"],
    tags: ["censorship", "books", "dystopia", "firemen"],
    image_url: "https://example.com/images/fahrenheit-451.jpg",
    created_at: new Date(),
    updated_at: new Date()
  },
  {
    book_id: 11,
    description: "A series of fantasy novels about children who discover a magical world through a wardrobe.",
    isbn: "978-0-06-447104-6",
    pages: 767,
    language: "English",
    publisher: "Geoffrey Bles",
    published_date: "1950-10-16",
    categories: ["Fiction", "Fantasy", "Children's Literature"],
    tags: ["magic", "wardrobe", "narnia", "adventure"],
    image_url: "https://example.com/images/narnia.jpg",
    created_at: new Date(),
    updated_at: new Date()
  },
  {
    book_id: 12,
    description: "A philosophical novel about a young Andalusian shepherd who travels from Spain to Egypt in search of a treasure.",
    isbn: "978-0-06-112241-5",
    pages: 163,
    language: "English",
    publisher: "HarperOne",
    published_date: "1988-01-01",
    categories: ["Fiction", "Philosophy", "Adventure"],
    tags: ["philosophy", "journey", "treasure", "spiritual"],
    image_url: "https://example.com/images/alchemist.jpg",
    created_at: new Date(),
    updated_at: new Date()
  },
  {
    book_id: 13,
    description: "A brief history of humankind, exploring how Homo sapiens came to dominate the world.",
    isbn: "978-0-06-231609-7",
    pages: 464,
    language: "English",
    publisher: "Harper",
    published_date: "2011-02-10",
    categories: ["Non-Fiction", "History", "Anthropology"],
    tags: ["history", "humanity", "evolution", "civilization"],
    image_url: "https://example.com/images/sapiens.jpg",
    created_at: new Date(),
    updated_at: new Date()
  },
  {
    book_id: 14,
    description: "A mystery thriller novel about a murder in the Louvre Museum and clues hidden in Leonardo da Vinci's paintings.",
    isbn: "978-0-385-50420-1",
    pages: 454,
    language: "English",
    publisher: "Doubleday",
    published_date: "2003-03-18",
    categories: ["Fiction", "Thriller", "Mystery"],
    tags: ["mystery", "louvre", "da vinci", "thriller"],
    image_url: "https://example.com/images/da-vinci-code.jpg",
    created_at: new Date(),
    updated_at: new Date()
  },
  {
    book_id: 15,
    description: "The first novel in the Harry Potter series, following Harry's discovery of his magical heritage and first year at Hogwarts.",
    isbn: "978-0-7475-3269-6",
    pages: 223,
    language: "English",
    publisher: "Bloomsbury",
    published_date: "1997-06-26",
    categories: ["Fiction", "Fantasy", "Young Adult"],
    tags: ["magic", "wizard", "hogwarts", "adventure"],
    image_url: "https://example.com/images/harry-potter.jpg",
    created_at: new Date(),
    updated_at: new Date()
  }
]);

// ============================================
// REVIEWS
// ============================================
db.reviews.insertMany([
  {
    book_id: 1,
    user_id: 2,
    user_name: "John Doe",
    rating: 5,
    comment: "An absolute masterpiece! The writing is beautiful and the story is timeless.",
    created_at: new Date(Date.now() - 20 * 24 * 60 * 60 * 1000),
    updated_at: new Date(Date.now() - 20 * 24 * 60 * 60 * 1000)
  },
  {
    book_id: 1,
    user_id: 3,
    user_name: "Jane Smith",
    rating: 4,
    comment: "Great classic novel. The symbolism is rich and the characters are well-developed.",
    created_at: new Date(Date.now() - 15 * 24 * 60 * 60 * 1000),
    updated_at: new Date(Date.now() - 15 * 24 * 60 * 60 * 1000)
  },
  {
    book_id: 2,
    user_id: 2,
    user_name: "John Doe",
    rating: 5,
    comment: "One of the best books I've ever read. Powerful message about justice and morality.",
    created_at: new Date(Date.now() - 18 * 24 * 60 * 60 * 1000),
    updated_at: new Date(Date.now() - 18 * 24 * 60 * 60 * 1000)
  },
  {
    book_id: 3,
    user_id: 4,
    user_name: "Bob Wilson",
    rating: 5,
    comment: "Chilling and prophetic. Still relevant today. A must-read for everyone.",
    created_at: new Date(Date.now() - 12 * 24 * 60 * 60 * 1000),
    updated_at: new Date(Date.now() - 12 * 24 * 60 * 60 * 1000)
  },
  {
    book_id: 3,
    user_id: 5,
    user_name: "Alice Brown",
    rating: 4,
    comment: "Disturbing but important. Orwell's vision of totalitarianism is haunting.",
    created_at: new Date(Date.now() - 8 * 24 * 60 * 60 * 1000),
    updated_at: new Date(Date.now() - 8 * 24 * 60 * 60 * 1000)
  },
  {
    book_id: 4,
    user_id: 3,
    user_name: "Jane Smith",
    rating: 5,
    comment: "A delightful romance with witty dialogue. Elizabeth Bennet is one of my favorite characters.",
    created_at: new Date(Date.now() - 14 * 24 * 60 * 60 * 1000),
    updated_at: new Date(Date.now() - 14 * 24 * 60 * 60 * 1000)
  },
  {
    book_id: 5,
    user_id: 2,
    user_name: "John Doe",
    rating: 3,
    comment: "Interesting perspective, but I found the main character a bit annoying at times.",
    created_at: new Date(Date.now() - 16 * 24 * 60 * 60 * 1000),
    updated_at: new Date(Date.now() - 16 * 24 * 60 * 60 * 1000)
  },
  {
    book_id: 7,
    user_id: 2,
    user_name: "John Doe",
    rating: 5,
    comment: "Fantastic adventure! Tolkien's world-building is incredible. Can't wait to read LOTR!",
    created_at: new Date(Date.now() - 10 * 24 * 60 * 60 * 1000),
    updated_at: new Date(Date.now() - 10 * 24 * 60 * 60 * 1000)
  },
  {
    book_id: 7,
    user_id: 5,
    user_name: "Alice Brown",
    rating: 5,
    comment: "A wonderful introduction to Middle-earth. Bilbo's journey is both exciting and heartwarming.",
    created_at: new Date(Date.now() - 5 * 24 * 60 * 60 * 1000),
    updated_at: new Date(Date.now() - 5 * 24 * 60 * 60 * 1000)
  },
  {
    book_id: 8,
    user_id: 4,
    user_name: "Bob Wilson",
    rating: 4,
    comment: "Clever allegory about power and corruption. Short but impactful.",
    created_at: new Date(Date.now() - 9 * 24 * 60 * 60 * 1000),
    updated_at: new Date(Date.now() - 9 * 24 * 60 * 60 * 1000)
  },
  {
    book_id: 13,
    user_id: 2,
    user_name: "John Doe",
    rating: 5,
    comment: "Fascinating overview of human history. Changed the way I think about civilization.",
    created_at: new Date(Date.now() - 3 * 24 * 60 * 60 * 1000),
    updated_at: new Date(Date.now() - 3 * 24 * 60 * 60 * 1000)
  },
  {
    book_id: 15,
    user_id: 3,
    user_name: "Jane Smith",
    rating: 5,
    comment: "Magical and enchanting! Perfect for readers of all ages. The world of Hogwarts is amazing.",
    created_at: new Date(Date.now() - 1 * 24 * 60 * 60 * 1000),
    updated_at: new Date(Date.now() - 1 * 24 * 60 * 60 * 1000)
  },
  {
    book_id: 15,
    user_id: 5,
    user_name: "Alice Brown",
    rating: 5,
    comment: "A timeless classic! The perfect blend of magic, adventure, and friendship.",
    created_at: new Date(Date.now() - 2 * 24 * 60 * 60 * 1000),
    updated_at: new Date(Date.now() - 2 * 24 * 60 * 60 * 1000)
  }
]);

// ============================================
// Summary
// ============================================
print("\n=== MongoDB Seed Data Summary ===");
print("Book Details: " + db.book_details.countDocuments());
print("Reviews: " + db.reviews.countDocuments());
print("\nSeed data inserted successfully!");

