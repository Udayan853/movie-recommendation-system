# Movie Recommendation System

A **microservices-based Go project** for managing users, movies, and personalized movie recommendations. All services communicate using **gRPC** and **protobufs**, with an **API gateway** exposed to end-users.

---

## 🏗️ Architecture

<img src="./assets/hld.svg">

**Explanation:**

* `API Gateway` is the single entry point for clients.
* All services communicate via **gRPC** internally.
* `Users` service talks directly to **MongoDB**, `Movies` service to **PostgreSQL**.
* `Recommendation` service fetches data from both `Users` and `Movies` services.

---

## ⚙️ Services

There are **four services**:

1. **users** – Manages user data (MongoDB).
2. **movies** – Manages movie records (PostgreSQL).
3. **recommendation** – Generates personalized movie recommendations.
4. **api-gateway** – Single entry point for end-users; exposes HTTP endpoints.

---

## 💾 Databases

* **MongoDB** – Accessed directly by the **users** service.
* **PostgreSQL** – Accessed directly by the **movies** service.

---

## 🔗 Service Communication

* All services communicate using **gRPC** and **protobufs**.
* Only the **API gateway** is exposed externally (`localhost:8000`).

---

## 📡 API Endpoints

### Health Check

```
GET /healthz
```

* Returns HTTP 200 if the system is healthy.

### Users

```
GET /api/users/{userId}
```

* Returns user details if `userId` exists.

```
POST /api/users
```

* **Request:**

```json
{
    "name": "abcd",
    "email": "abcd@gmail.com"
}
```

* **Response (if created):**

```json
{
    "id": "user_id"
}
```

### Movies

```
GET /api/movies/{movieId}
```

* Returns the movie record for `movieId` if it exists.

```
GET /api/movies?records={recordCount}
```

* Returns `{recordCount}` number of movie records.

```
POST /api/movies
```

* **Request:**

```json
{
    "name": "movie_name",
    "genre": "movie_genre"
}
```

* **Response:**

```json
{
    "id": "_id",
    "name": "movie_name",
    "genre": "movie_genre"
}
```

### Recommendations

```
POST /api/recommendations
```

* **Request:**

```json
{
    "id": "user_id"
}
```

* **Response:**
  List of movie objects in JSON format.

---

## Recommendation Algorithm

The recommendation service uses **collaborative filtering with depth 1** to generate personalized movie recommendations based on user preferences and viewing history.

---

## Getting Started

### Using `make`

```bash
make build && make run
```

### Using `docker-compose`

```bash
docker-compose build && docker-compose up
```

