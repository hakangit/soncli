package models

import "time"

// JellyseerrRequest represents a media request
type JellyseerrRequest struct {
	ID          int                    `json:"id"`
	Status      int                    `json:"status"` // 1 = pending, 2 = approved, 3 = declined
	Media       JellyseerrMedia        `json:"media"`
	RequestedBy JellyseerrUser         `json:"requestedBy"`
	ModifiedBy  *JellyseerrUser        `json:"modifiedBy"`
	CreatedAt   time.Time              `json:"createdAt"`
	UpdatedAt   time.Time              `json:"updatedAt"`
	Type        string                 `json:"type"` // "movie" or "tv"
	Is4k        bool                   `json:"is4k"`
	ServerID    int                    `json:"serverId"`
	ProfileID   int                    `json:"profileId"`
	RootFolder  string                 `json:"rootFolder"`
	Seasons     []JellyseerrSeason     `json:"seasons,omitempty"`
}

// JellyseerrMedia represents media information
type JellyseerrMedia struct {
	ID            int       `json:"id"`
	TMDBID        int       `json:"tmdbId"`
	TVDBID        int       `json:"tvdbId,omitempty"`
	Status        int       `json:"status"`
	MediaType     string    `json:"mediaType"`
	CreatedAt     time.Time `json:"createdAt"`
	UpdatedAt     time.Time `json:"updatedAt"`
	LastSeasonChange time.Time `json:"lastSeasonChange,omitempty"`
}

// JellyseerrUser represents a user
type JellyseerrUser struct {
	ID          int    `json:"id"`
	Email       string `json:"email"`
	Username    string `json:"username,omitempty"`
	PlexUsername string `json:"plexUsername,omitempty"`
	DisplayName string `json:"displayName"`
	Avatar      string `json:"avatar,omitempty"`
}

// JellyseerrSeason represents a TV season request
type JellyseerrSeason struct {
	SeasonNumber int `json:"seasonNumber"`
	Status       int `json:"status"`
}

// JellyseerrRequestsResponse represents the response from /api/v1/request
type JellyseerrRequestsResponse struct {
	PageInfo struct {
		Pages   int `json:"pages"`
		PageSize int `json:"pageSize"`
		Results int `json:"results"`
		Page    int `json:"page"`
	} `json:"pageInfo"`
	Results []JellyseerrRequest `json:"results"`
}

// JellyseerrSearchResult represents a search result for media
type JellyseerrSearchResult struct {
	ID          int     `json:"id"`
	MediaType   string  `json:"mediaType"` // "movie" or "tv"
	Title       string  `json:"title"`
	Name        string  `json:"name,omitempty"`
	Overview    string  `json:"overview"`
	PosterPath  string  `json:"posterPath"`
	ReleaseDate string  `json:"releaseDate,omitempty"`
	FirstAirDate string `json:"firstAirDate,omitempty"`
	VoteAverage float64 `json:"voteAverage"`
	MediaInfo   *JellyseerrMediaInfo `json:"mediaInfo,omitempty"`
}

// JellyseerrMediaInfo contains request status for a media item
type JellyseerrMediaInfo struct {
	ID       int    `json:"id"`
	Status   int    `json:"status"`
	Requests []JellyseerrRequest `json:"requests,omitempty"`
}

// JellyseerrCreateRequest represents a request to create a new media request
type JellyseerrCreateRequest struct {
	MediaID    int         `json:"mediaId"`
	MediaType  string      `json:"mediaType"` // "movie" or "tv"
	Is4k       bool        `json:"is4k,omitempty"`
	ServerID   int         `json:"serverId,omitempty"`
	ProfileID  int         `json:"profileId,omitempty"`
	RootFolder string      `json:"rootFolder,omitempty"`
	Seasons    interface{} `json:"seasons,omitempty"` // For TV shows: string "all" or []int for specific seasons
}

// GetStatusString returns a human-readable status string
func (r *JellyseerrRequest) GetStatusString() string {
	switch r.Status {
	case 1:
		return "Pending"
	case 2:
		return "Approved"
	case 3:
		return "Declined"
	default:
		return "Unknown"
	}
}

// GetMediaTitle returns the title of the media
func (s *JellyseerrSearchResult) GetMediaTitle() string {
	if s.Title != "" {
		return s.Title
	}
	return s.Name
}
