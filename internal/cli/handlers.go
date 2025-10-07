package cli

import (
	"database/sql"
	"fmt"
	"strconv"
	"time"

	"github.com/Horlarhyinka/gator/internal/database"
	"github.com/Horlarhyinka/gator/internal/rss"
	"github.com/google/uuid"
	"github.com/lib/pq"
)

func HandleRegister(s *State, cmd Command) error{
	if(len(cmd.Arguments) == 0){
		return fmt.Errorf("command name is not provided")
	}
	name := cmd.Arguments[0]
	existing, err := s.Db.GetUserByName(*s.Ctx, name); if err != nil{
		if err != sql.ErrNoRows{
		return fmt.Errorf("unable to fetch user: %w", err)
		}
	}
	emptyUser := database.User{}
	if existing != emptyUser {
		return fmt.Errorf("a user with name %q is already registered", name)
	}
	params := database.CreateUserParams{
		Name: name,
		CreatedAt: sql.NullTime{Time: time.Now(), Valid: true},
		UpdatedAt: sql.NullTime{Time: time.Now(), Valid: true},
		ID: uuid.New(),
	}
	newUser, err := s.Db.CreateUser(*s.Ctx, params); if err != nil{
		return fmt.Errorf("failed to create user: %w", err)
	}
	s.Config.CurrentUsername = name
	s.Config.SetUser()
	fmt.Println("User registered:", newUser)
	return nil
}

func HandleLogin(s *State, cmd Command) error{

	if(len(cmd.Arguments) == 0){
		return fmt.Errorf("username is not provided")
	}
	name := cmd.Arguments[0]
	existing, err := s.Db.GetUserByName(*s.Ctx, name); if err != nil{
		if err == sql.ErrNoRows{
			return fmt.Errorf("user is not registered")
		}
		return fmt.Errorf("unable to fetch user: %w", err)
	}
	emptyUser := database.User{}
	if existing == emptyUser{
		return fmt.Errorf("user is not registered")
	}
	s.Config.CurrentUsername = cmd.Arguments[0]
	err = s.Config.SetUser(); if err != nil {
		return fmt.Errorf("unable to set config username: %w", err)
	}
	fmt.Printf("current user set to %s\n", cmd.Arguments[0])
	return nil
}

func HandleReset(s *State, cmd Command) error{

	execresult, err := s.Db.DeleteAll(*s.Ctx); if err != nil{
		return err
	}

	fmt.Println("Users deleted", execresult)
	return nil

}

func HandleGetUsers(s *State, cmd Command) error{
	users, err := s.Db.GetUsers(*s.Ctx); if err != nil{
		if err == sql.ErrNoRows{
			return nil
		}
		return err
	}
	for _, user := range users{
		txt := "* " + user.Name
		if user.Name == s.Config.CurrentUsername{
			txt += " (current)"
		}
		fmt.Println(txt)
	}
	return nil
	
}

func HandleAggregate(s *State, cmd Command) error{
	if len(cmd.Arguments) < 1{
		return fmt.Errorf("time differeence (e.g 1s, 1m, 1h) must be provided")
	}
	time_diff := cmd.Arguments[0]
	fmt.Println("Collecting feeds every", time_diff)
	errChannel := make(chan error, 1)
	go func(){
		duration, err := time.ParseDuration(time_diff); if err != nil {
			return 
		}
		ticker := time.NewTicker(duration)
		defer ticker.Stop()
		for{
		<- ticker.C
		fmt.Println("Ticked!!!")
		err = ScrapeFeeds(s); if err != nil{
			errChannel <- err
		}
		}
	}()
	err :=<- errChannel
	return err
}

func HandleAddFeed(s *State, cmd Command) error{
	if len(cmd.Arguments) < 2{
		return fmt.Errorf("feed name and url must be provided")
	}
	username := s.Config.CurrentUsername
	user, err := s.Db.GetUserByName(*s.Ctx, username); if err != nil{
		return err
	}
	fetchFeedParams := database.GetUserFeedByUrlParams{
		UserID: user.ID,
		Url: cmd.Arguments[1],
	}
	existingFeed, err := s.Db.GetUserFeedByUrl(*s.Ctx, fetchFeedParams); if err != nil{
		if err != sql.ErrNoRows{
			return err
		}
	}
	emptyFeed := database.Feed{}
	if existingFeed != emptyFeed{
		return fmt.Errorf("feed with url %q already exists with name %s", existingFeed.Url, existingFeed.Name)
	}
	feedParams := database.CreateFeedParams{
		UserID: user.ID,
		Name: cmd.Arguments[0],
		Url: cmd.Arguments[1],
		ID: uuid.New(),
		CreatedAt: sql.NullTime{Time: time.Now(), Valid: true },
		UpdatedAt: sql.NullTime{Time: time.Now(), Valid: true },
	}

	newFeed, err := s.Db.CreateFeed(*s.Ctx, feedParams); if err != nil {
		return err
	}

	fmt.Println("New Feed Created Successfully:", newFeed)
	feedFollowParam := database.CreateFeedFollowParams{
		FeedID: newFeed.ID,
		UserID: user.ID,
		ID: uuid.New(),
		CreatedAt: sql.NullTime{Time: time.Now(), Valid: true},
		UpdatedAt: sql.NullTime{Time: time.Now(), Valid: true},
	}
	_, err = s.Db.CreateFeedFollow(*s.Ctx, feedFollowParam); if err != nil {
		return fmt.Errorf("feed follow was not created: %w", err)
	}

	return nil
}

func HandleGetFeeds(s *State, cmd Command) error{

	feeds, err := s.Db.GetAllFeeds(*s.Ctx); if err != nil {
		return err
	}
	fmt.Println("All Feeds\n", feeds)
	return nil
}

func HandleFollowFeed(s *State, cmd Command) error{

	if len(cmd.Arguments) < 1{
		return fmt.Errorf("feed url is required")
	}
	url := cmd.Arguments[0]
	feed, err := s.Db.GetFeedByUrl(*s.Ctx, url); if err != nil{
		return fmt.Errorf("could not fetch feed: %w", err)
	}
	user, err := s.Db.GetUserByName(*s.Ctx, s.Config.CurrentUsername); if err != nil {
		return fmt.Errorf("user not found: %w", err)
	}
	feedFollowParam := database.CreateFeedFollowParams{
		FeedID: feed.ID,
		UserID: user.ID,
		ID: uuid.New(),
		CreatedAt: sql.NullTime{Time: time.Now(), Valid: true},
		UpdatedAt: sql.NullTime{Time: time.Now(), Valid: true},
	}
	_, err = s.Db.CreateFeedFollow(*s.Ctx, feedFollowParam); if err != nil {
		return fmt.Errorf("failed to create feed follow: %w", err)
	}
	fmt.Println(feed.Name)
	fmt.Println(user.Name)
	return nil
}

func HandleGetUserFollowFeeds(s *State, cmd Command) error{
	user, err := s.Db.GetUserByName(*s.Ctx, s.Config.CurrentUsername); if err != nil {
		return fmt.Errorf("user not found: %w", err)
	}
	userFeedFollows, err := s.Db.GetFeedFollowsForUser(*s.Ctx, user.ID); if err != nil {
		if err == sql.ErrNoRows{
			fmt.Println("No follows yet.")
			return nil
		}
		return fmt.Errorf("unable to get feed follows: %w", err)
	}
	for _, f := range userFeedFollows{
		fmt.Println(f.FeedName)
	}
	return nil
}

func MiddlewareLoggedIn(handler func(s *State, cmd Command, user database.User) error) func(*State, Command) error{
	return nil
}

func HandleUnfollow(s *State, cmd Command) error{
	user, err := s.Db.GetUserByName(*s.Ctx, s.Config.CurrentUsername); if err != nil {
		return fmt.Errorf("user not found: %w", err)
	}
	if len(cmd.Arguments) < 1{
		return fmt.Errorf("feed url is required")
	}
	feed, err := s.Db.GetFeedByUrl(*s.Ctx, cmd.Arguments[0]); if err != nil {
			if err == sql.ErrNoRows{
				return fmt.Errorf("feed not found")
			}
		return err
	}

	deletePatams := database.DeleteUserFeedFollowParams{
		UserID: user.ID,
		FeedID: feed.ID,
	}
	_, err = s.Db.DeleteUserFeedFollow(*s.Ctx, deletePatams); if err != nil {
		return err
	}
	return nil
}


func ScrapeFeeds(s *State) error{

	feed, err := s.Db.GetNextFeedToFetch(*s.Ctx); if err != nil {
		return err
	}
	_, err = s.Db.MarkFeedFetched(*s.Ctx, feed.ID); if err != nil {
		return err
	}
	feedContent, err := rss.FetchFeed(*s.Ctx, feed.Url); if err != nil {
		return err
	}
	for _, fc := range feedContent.Channel.Item{
		layout := time.RFC1123Z
		publishedDate, err := time.Parse(layout, fc.PubDate); if err != nil{
			return fmt.Errorf("error parsing pub time: %w", err)
		}
		CreatePostParam := database.CreatePostParams{
			ID: uuid.New(),
			Title: fc.Title,
			Url: fc.Link,
			PublishedAt: sql.NullTime{Time: publishedDate, Valid: true},
			FeedID: feed.ID,
		}
		post, err := s.Db.CreatePost(*s.Ctx, CreatePostParam); if err != nil{
			// Check for unique violation (duplicate key) using pq error code 23505
			if pqErr, ok := err.(*pq.Error); !ok || pqErr.Code != "23505" {
				fmt.Println(err)
			}
		}
		fmt.Println("Post created:", post.Title)

	}
	return nil
}

func HandleBrowse(s *State, cmd Command) error{

	limit := 2
	if len(cmd.Arguments) >= 1 {
	num, err := strconv.Atoi(cmd.Arguments[0]); if err != nil {
		return err
	}

	if num != 0 {
		limit = num
	}
	}

	user, err := s.Db.GetUserByName(*s.Ctx, s.Config.CurrentUsername); if err != nil {
		return fmt.Errorf("user not found: %w", err)
	}
	params := database.GetUserPostsParams{
		Limit: int32(limit),
		UserID: user.ID,
	}
	posts, err := s.Db.GetUserPosts(*s.Ctx, params); if err != nil {
		if err == sql.ErrNoRows{
			fmt.Println("No rows found")
			return nil
		}
		return err
	}
	fmt.Println(posts)
	
	return nil
}