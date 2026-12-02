package model

import (
	"encoding/json"
	"time"
)

type Category struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
	Slug string `json:"slug"`
}

type Story struct {
	ID             int          `json:"id"`
	Title          string       `json:"title"`
	Level          string       `json:"level"`
	CategoryID     int          `json:"category_id"`
	Category       *Category    `json:"category,omitempty"`
	CoverURL       string       `json:"cover_url"`
	Author         string       `json:"author"`
	Status         string       `json:"status"`
	CreatedAt      time.Time    `json:"created_at"`
	UpdatedAt      time.Time    `json:"updated_at"`
	Paragraphs     []Paragraph  `json:"paragraphs,omitempty"`
	Voices         []StoryVoice `json:"voices,omitempty"`
	ReviewCount    int          `json:"review_count"`
	LastReviewedAt *time.Time   `json:"last_reviewed_at"`
}

type Paragraph struct {
	ID              int                    `json:"id"`
	StoryID         int                    `json:"story_id"`
	Position        int                    `json:"position"`
	Content         string                 `json:"content"`
	PronunciationES string                 `json:"pronunciation_es"`
	Images          []ParagraphImage       `json:"images"`
	AudioURL        string                 `json:"audio_url"`
	Translations    []ParagraphTranslation `json:"translations,omitempty"`
	Vocabulary      []Vocabulary           `json:"vocabulary,omitempty"`
	WordTimestamps  []WordTimestamp        `json:"word_timestamps,omitempty"`
}

type ParagraphImage struct {
	ID          int    `json:"id"`
	ParagraphID int    `json:"paragraph_id"`
	ImageURL    string `json:"image_url"`
	Position    int    `json:"position"`
}

type ParagraphTranslation struct {
	ID          int    `json:"id"`
	ParagraphID int    `json:"paragraph_id"`
	Language    string `json:"language"`
	Content     string `json:"content"`
	AudioURL    string `json:"audio_url,omitempty"`
}

type Vocabulary struct {
	ID          int    `json:"id"`
	ParagraphID int    `json:"paragraph_id"`
	Word        string `json:"word"`
	Definition  string `json:"definition"`
}

type VoiceTimestamp struct {
	ParagraphID int `json:"paragraph_id"`
	StartMs     int `json:"start_ms"`
	EndMs       int `json:"end_ms"`
}

type WordTimestamp struct {
	ParagraphID int    `json:"paragraph_id"`
	WordIndex   int    `json:"word_index"`
	Word        string `json:"word"`
	StartMs     int    `json:"start_ms"`
	EndMs       int    `json:"end_ms"`
}

type StoryVoice struct {
	ID             int              `json:"id"`
	StoryID        int              `json:"story_id"`
	Name           string           `json:"name"`
	AudioURL       string           `json:"audio_url"`
	Timestamps     []VoiceTimestamp `json:"timestamps"`
	WordTimestamps []WordTimestamp  `json:"word_timestamps"`
}

type UserProgress struct {
	ID          int        `json:"id"`
	UserID      string     `json:"user_id"`
	StoryID     int        `json:"story_id"`
	VoiceID     *int       `json:"voice_id"`
	Completed   bool       `json:"completed"`
	CompletedAt *time.Time `json:"completed_at"`
}

// --- Request bodies ---

type CreateStoryRequest struct {
	Title      string `json:"title"`
	Level      string `json:"level"`
	CategoryID int    `json:"category_id"`
	CoverURL   string `json:"cover_url"`
	Author     string `json:"author"`
}

type CreateParagraphRequest struct {
	Position int      `json:"position"`
	Content  string   `json:"content"`
	Images   []string `json:"images"`
	AudioURL string   `json:"audio_url"`
}

type CreateTranslationRequest struct {
	Language string `json:"language"`
	Content  string `json:"content"`
}

type CreateVocabularyRequest struct {
	Word       string `json:"word"`
	Definition string `json:"definition"`
}

type CreateVoiceRequest struct {
	Name       string           `json:"name"`
	AudioURL   string           `json:"audio_url"`
	Timestamps []VoiceTimestamp `json:"timestamps"`
}

// --- Full story creation (single request) ---

type FullParagraph struct {
	Position        int                        `json:"position"`
	Content         string                     `json:"content"`
	PronunciationES string                     `json:"pronunciation_es"`
	Images          []string                   `json:"images"`
	AudioURL        string                     `json:"audio_url"`
	Translations    []CreateTranslationRequest `json:"translations"`
	Vocabulary      []CreateVocabularyRequest  `json:"vocabulary"`
}

type CreateFullStoryRequest struct {
	Title      string               `json:"title"`
	Level      string               `json:"level"`
	CategoryID int                  `json:"category_id"`
	CoverURL   string               `json:"cover_url"`
	Author     string               `json:"author"`
	Paragraphs []FullParagraph      `json:"paragraphs"`
	Voices     []CreateVoiceRequest `json:"voices"`
}

// MarshalTimestamps serializes timestamps to JSON for DB storage.
func (v *StoryVoice) MarshalTimestamps() ([]byte, error) {
	if v.Timestamps == nil {
		return []byte("[]"), nil
	}
	return json.Marshal(v.Timestamps)
}

type StoryReview struct {
	ID         int       `json:"id"`
	UserID     string    `json:"user_id"`
	StoryID    int       `json:"story_id"`
	ReviewedAt time.Time `json:"reviewed_at"`
}

type UserVocabulary struct {
	ID        int       `json:"id"`
	UserID    string    `json:"user_id"`
	StoryID   int       `json:"story_id"`
	Phrase    string    `json:"phrase"`
	Position  int       `json:"position"`
	AudioURL  string    `json:"audio_url"`
	CreatedAt time.Time `json:"created_at"`
	// From the matching phrase in the user's story phrase playlist; only filled when listing.
	TranslationES   string `json:"translation_es,omitempty"`
	PronunciationES string `json:"pronunciation_es,omitempty"`
	// The phrase's clip inside the paragraph audio, when it has one.
	SourceAudioURL string `json:"source_audio_url,omitempty"`
	SourceStartMs  int    `json:"source_start_ms,omitempty"`
	SourceEndMs    int    `json:"source_end_ms,omitempty"`
}

type AddUserVocabularyRequest struct {
	Phrase   string `json:"phrase"`
	Language string `json:"language"` // target language of the story (en/pt); defaults to en
}

type UserStats struct {
	TotalReviews   int            `json:"total_reviews"`
	Streak         int            `json:"streak"`
	DailyReviews   []StatPeriod   `json:"daily_reviews"`
	MonthlyReviews []StatPeriod   `json:"monthly_reviews"`
	YearlyReviews  []StatPeriod   `json:"yearly_reviews"`
	HistorySummary []StorySummary `json:"history_summary"`
}

type StatPeriod struct {
	Period string `json:"period"` // e.g. "2026-04-26", "2026-04", "2026"
	Count  int    `json:"count"`
}

type StorySummary struct {
	StoryID      int       `json:"story_id"`
	Title        string    `json:"title"`
	ReviewCount  int       `json:"review_count"`
	LastReviewed time.Time `json:"last_reviewed"`
}

type Playlist struct {
	ID          int       `json:"id"`
	UserID      string    `json:"user_id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	IsFavorite  bool      `json:"is_favorite"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
	StoryCount  int       `json:"story_count"`
	Role        string    `json:"role"`                 // owner | editor | read
	OwnerName   string    `json:"owner_name,omitempty"` // set for shared playlists
}

type PlaylistShare struct {
	UserID     string    `json:"user_id"`
	FullName   string    `json:"full_name"`
	Email      string    `json:"email"`
	Permission string    `json:"permission"`
	CreatedAt  time.Time `json:"created_at"`
}

type ShareCandidate struct {
	UserID   string `json:"user_id"`
	FullName string `json:"full_name"`
	Email    string `json:"email"`
}

type CreatePlaylistRequest struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

type AddStoryToPlaylistRequest struct {
	StoryID int `json:"story_id"`
}

type StorySentence struct {
	ID          int       `json:"id"`
	StoryID     int       `json:"story_id"`
	ParagraphID *int      `json:"paragraph_id"`
	En          string    `json:"en"`
	Es          string    `json:"es"`
	Position    int       `json:"position"`
	CreatedAt   time.Time `json:"created_at"`
}

type UserSentenceAttempt struct {
	ID         int       `json:"id"`
	UserID     string    `json:"user_id"`
	SentenceID int       `json:"sentence_id"`
	IsCorrect  bool      `json:"is_correct"`
	UserAnswer string    `json:"user_answer,omitempty"`
	CreatedAt  time.Time `json:"created_at"`
}

type EvaluateSentenceRequest struct {
	IsCorrect  bool   `json:"is_correct"`
	UserAnswer string `json:"user_answer"`
}

type SentenceStats struct {
	SentenceID    int    `json:"sentence_id"`
	En            string `json:"en"`
	Es            string `json:"es"`
	CorrectCount  int    `json:"correct_count"`
	FailedCount   int    `json:"failed_count"`
	TotalAttempts int    `json:"total_attempts"`
}
