package posts

import "database/sql"

type Repository interface {
	Create(req CreateRequest) (int64, error)
	List(limit, offset int) ([]Post, error)
	GetByID(id int) (Post, error)
	Update(id int, req UpdateRequest) (rowsAffected int64, err error)
	Delete(id int) (rowsAffected int64, err error)
}

type mysqlRepo struct{ db *sql.DB }

func NewRepository(db *sql.DB) Repository { return &mysqlRepo{db: db} }

func (r *mysqlRepo) Create(req CreateRequest) (int64, error) {
	res, err := r.db.Exec(`
		INSERT INTO posts (title, content, category, status)
		VALUES (?, ?, ?, ?)
	`, req.Title, req.Content, req.Category, req.Status)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func (r *mysqlRepo) List(limit, offset int) ([]Post, error) {
	rows, err := r.db.Query(`
		SELECT id, title, content, category, status, created_date, updated_date
		FROM posts
		ORDER BY id DESC
		LIMIT ? OFFSET ?
	`, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := []Post{}
	for rows.Next() {
		var p Post
		if err := rows.Scan(&p.ID, &p.Title, &p.Content, &p.Category, &p.Status, &p.CreatedDate, &p.UpdatedDate); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

func (r *mysqlRepo) GetByID(id int) (Post, error) {
	var p Post
	err := r.db.QueryRow(`
		SELECT id, title, content, category, status, created_date, updated_date
		FROM posts
		WHERE id = ?
	`, id).Scan(&p.ID, &p.Title, &p.Content, &p.Category, &p.Status, &p.CreatedDate, &p.UpdatedDate)
	return p, err
}

func (r *mysqlRepo) Update(id int, req UpdateRequest) (int64, error) {
	res, err := r.db.Exec(`
		UPDATE posts
		SET title=?, content=?, category=?, status=?
		WHERE id=?
	`, req.Title, req.Content, req.Category, req.Status, id)
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}

func (r *mysqlRepo) Delete(id int) (int64, error) {
	res, err := r.db.Exec(`DELETE FROM posts WHERE id=?`, id)
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}
