package main

import (
	"log"
	"strconv"

	"github.com/gofiber/fiber/v2"
)

type Movie struct {
	ID       int     `json:"id"`
	Name     string  `json:"title"`
	Duration int     `json:"duration"`
	Genre    string  `json:"genre"`
	Rating   float64 `json:"rating"`
}

var movies = []Movie{
	{ID: 1, Name: "Зверополис", Duration: 108, Genre: "анимация, комедия", Rating: 8.1}, // 0
	{ID: 2, Name: "28 лет спустя", Duration: 115, Genre: "ужасы, триллер", Rating: 7.4},
	{ID: 3, Name: "Вечность", Duration: 102, Genre: "драма, фантастика", Rating: 6.8},
	{ID: 4, Name: "Аватар", Duration: 162, Genre: "фантастика, приключения", Rating: 8.0},
	{ID: 5, Name: "Начало", Duration: 148, Genre: "фантастика, триллер", Rating: 8.8},
}

func getMovies(c *fiber.Ctx) error {
	limitStr := c.Query("limit")
	limit, err := strconv.Atoi(limitStr)

	if err != nil || limit <= 0 {
		limit = len(movies)
	}

	return c.Status(200).JSON(movies[:limit])
}

func main() {
	app := fiber.New()

	app.Get("/movies", getMovies)

	// GET /movies/:id
	app.Get("/movies/:id", func(c *fiber.Ctx) error {
		idStr := c.Params("id")
		id, err := strconv.Atoi(idStr)

		if err != nil {
			return c.Status(400).JSON(fiber.Map{
				"error": "Invalid ID",
			})
		}

		for _, movie := range movies {
			if movie.ID == id {
				return c.JSON(movie)
			}
		}

		return c.Status(404).JSON(fiber.Map{
			"error": "Movie not found",
		})
	})

	// POST/movies

	app.Post("/movies", func(c *fiber.Ctx) error {
		var movie Movie

		if err := c.BodyParser(&movie); err != nil {
			return c.Status(400).JSON(fiber.Map{
				"error": "invalid json",
			})
		}

		movie.ID = len(movies) + 1 // инкремент
		movies = append(movies, movie)

		return c.Status(201).JSON(movie)
	})

	//DELETE /movies/:id

	app.Delete("/movies/:id", func(c *fiber.Ctx) error {
		id, _ := strconv.Atoi(c.Params("id"))

		for i, movie := range movies {
			if movie.ID == id {
				movies = append(movies[:i], movies[i+1:]...)
				return c.SendStatus(204)
			}
		}

		return c.Status(404).JSON(fiber.Map{
			"error": "Movie not found",
		})
	})

	// PUT /movies/:id

	app.Put("/movies/:id", func(c *fiber.Ctx) error {
		id, _ := strconv.Atoi(c.Params("id"))

		var updated Movie
		if err := c.BodyParser(&updated); err != nil {
			return c.Status(400).JSON(fiber.Map{
				"error": "invalid json",
			})

		}
		for i, movie := range movies {
			if movie.ID == id {
				updated.ID = id
				movies[i] = updated
				return c.JSON(updated)
			}
		}

		return c.Status(404).JSON(fiber.Map{
			"error": "movie not found",
		})
	})

	// PATCH /movies/:id

	app.Patch("/movies/:id", func(c *fiber.Ctx) error {
		id, _ := strconv.Atoi(c.Params("id"))

		var data map[string]interface{}
		if err := c.BodyParser(&data); err != nil {
			return c.Status(400).JSON(fiber.Map{
				"error": "invalid json",
			})
		}

		for i, movie := range movies {

			if movie.ID == id {
				log.Println(movie.Name, movie.Duration, movie.Genre, movie.Rating)
				if name, ok := data["title"].(string); ok {
					movie.Name = name
					log.Println("title", name)
				}
				if duration, ok := data["duration"].(float64); ok {
					movie.Duration = int(duration)
					log.Println("duration", duration)
				}
				if genre, ok := data["genre"].(string); ok {
					movie.Genre = genre
					log.Println("genre", genre)
				}
				if rating, ok := data["rating"].(float64); ok {
					movie.Rating = float64(rating)
				}
				movies[i] = movie
				return c.JSON(movie)
			}
		}

		return c.Status(404).JSON(fiber.Map{
			"error": "movie not found",
		})
	})
	app.Listen(":3000")
}
