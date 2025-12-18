// Seed MongoDB cho chi tiết sách
// Chạy bằng:
//   mongo --host localhost --port 27017 mongo_seed.js

db = connect("mongodb://localhost:27017/bookstore");

db.book_details.insertMany([
  {
    book_id: 1,
    description: "Giới thiệu Go theo phong cách thực chiến, ví dụ bám sát backend.",
    tags: ["go", "backend", "web"]
  },
  {
    book_id: 2,
    description: "Tư duy thiết kế hệ thống, trade-off và pattern dưới góc nhìn senior.",
    tags: ["system-design", "architecture"]
  },
  {
    book_id: 3,
    description: "Cuốn sách kinh điển về clean code và best practices.",
    tags: ["clean-code", "best-practice"]
  }
]);

db.reviews.insertMany([
  {
    book_id: 1,
    user_id: 1,
    rating: 5,
    content: "Sách rất dễ hiểu, ví dụ sát với backend thực tế.",
    created_at: new Date()
  },
  {
    book_id: 3,
    user_id: 1,
    rating: 4,
    content: "Clean Code kinh điển, nhưng hơi khó đọc cho beginner.",
    created_at: new Date()
  }
]);



