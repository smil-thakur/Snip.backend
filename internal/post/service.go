package post

import (
	"context"

	"cloud.google.com/go/firestore"

	"snips-backend/internal/user"
)

// Service contains snip business logic on top of the Repository.
type Service struct {
	repo          *Repository
	users         *user.Service
	db            *firestore.Client
	storageBucket string
}

// NewService builds a Service backed by repo and the user service (for
// denormalizing author info onto each snip). storageBucket is the Firebase
// Storage bucket embedded media must be hosted on (see media.go).
func NewService(repo *Repository, users *user.Service, db *firestore.Client, storageBucket string) *Service {
	return &Service{repo: repo, users: users, db: db, storageBucket: storageBucket}
}

// Create publishes a new snip authored by uid.
func (s *Service) Create(ctx context.Context, uid string, req CreateSnipRequest) (*Snip, error) {
	if err := validateNotEmpty(req.ContentText, req.ContentHTML); err != nil {
		return nil, err
	}
	if err := validateMediaSrcs(req.ContentHTML, s.storageBucket); err != nil {
		return nil, err
	}

	author, err := s.users.Profile(ctx, uid)
	if err != nil {
		return nil, err
	}

	snip := &Snip{
		AuthorUID:      uid,
		AuthorUsername: author.Username,
		AuthorName:     author.DisplayName,
		AuthorPhotoURL: author.PhotoURL,
		ContentDelta:   req.ContentDelta,
		ContentHTML:    req.ContentHTML,
		ContentText:    req.ContentText,
		Tags:           normalizeTags(req.Tags),
		ContentTokens:  tokenize(req.ContentText),
	}

	created, err := s.repo.Create(ctx, snip)
	if err != nil {
		return nil, err
	}

	_ = s.db.RunTransaction(ctx, func(ctx context.Context, tx *firestore.Transaction) error {
		return s.users.IncrementSnipsCount(tx, uid, 1)
	})

	return created, nil
}

// Update overwrites an existing snip's content/tags, provided uid authored it.
func (s *Service) Update(ctx context.Context, id, uid string, req UpdateSnipRequest) (*Snip, error) {
	if err := validateNotEmpty(req.ContentText, req.ContentHTML); err != nil {
		return nil, err
	}
	if err := validateMediaSrcs(req.ContentHTML, s.storageBucket); err != nil {
		return nil, err
	}
	return s.repo.Update(ctx, id, uid, req.ContentDelta, req.ContentHTML, req.ContentText, normalizeTags(req.Tags))
}

// Get fetches a single snip by ID.
func (s *Service) Get(ctx context.Context, id string) (*Snip, error) {
	return s.repo.GetByID(ctx, id)
}

// Delete removes a snip, if requesterUID authored it.
func (s *Service) Delete(ctx context.Context, id, requesterUID string) error {
	if err := s.repo.Delete(ctx, id, requesterUID); err != nil {
		return err
	}
	return s.db.RunTransaction(ctx, func(ctx context.Context, tx *firestore.Transaction) error {
		return s.users.IncrementSnipsCount(tx, requesterUID, -1)
	})
}

// ListByAuthor returns a page of snips authored by username's account.
func (s *Service) ListByAuthor(ctx context.Context, authorUID string, limit int, cursor string) (*Page, error) {
	return s.repo.ListByAuthor(ctx, authorUID, normalizeLimit(limit), cursor)
}

// ListByAuthors returns a page of snips from any of the given authors.
func (s *Service) ListByAuthors(ctx context.Context, authorUIDs []string, limit int, cursor string) (*Page, error) {
	return s.repo.ListByAuthors(ctx, authorUIDs, normalizeLimit(limit), cursor)
}

// ListRecent returns a page of the newest public snips.
func (s *Service) ListRecent(ctx context.Context, limit int, cursor string) (*Page, error) {
	return s.repo.ListRecent(ctx, normalizeLimit(limit), cursor)
}

// ListTop returns a page of the most-liked public snips.
func (s *Service) ListTop(ctx context.Context, limit int, cursor string) (*Page, error) {
	return s.repo.ListTop(ctx, normalizeLimit(limit), cursor)
}

// Search finds snips matching either tags or a free-text query. Firestore
// only allows one array-contains-any filter per query, so if both tags and
// a query are supplied, tags take priority and the text query is ignored.
func (s *Service) Search(ctx context.Context, query string, tags []string, limit int, cursor string) (*Page, error) {
	normalizedTags := normalizeTags(tags)
	var tokens []string
	if len(normalizedTags) == 0 {
		tokens = tokenize(query)
	}
	return s.repo.Search(ctx, normalizedTags, tokens, normalizeLimit(limit), cursor)
}

func normalizeLimit(limit int) int {
	if limit <= 0 || limit > 50 {
		return 20
	}
	return limit
}
