package main

import (
	"context"
	"net/http"
	"encoding/xml"
	"html"
	"time"
	"io"
	"fmt"
	"strings"
	"github.com/codevory/Gator/blogAggregator/internal/database"
)
type RSSFeed struct {
  Channel struct {
  Title string `xml:"title"`
  Link string `xml:"link"`
  Description string `xml:"description"`
  Item []RSSItem `xml:"item"`
 } `xml:"channel"`
}

type RSSItem struct {
 Title string `xml:"title"`
 Link string `xml:"link"`
 Description string `xml:"description"`
 PubDate string `xml:"pubDate"`
}

func fetchFeed(ctx context.Context, feedURL string)(*RSSFeed,error){
	if feedURL == "" {
		return nil,fmt.Errorf("requires a valid feedURL, got: %s",feedURL)
	}

	req,err := http.NewRequestWithContext(ctx,"GET",feedURL,nil)
	if err != nil {
		return nil,err
	}

	req.Header.Set("User-Agent","Gator")
	Client := &http.Client{
		Timeout: 10 * time.Second,
	}

	res,err := Client.Do(req)
	if err != nil {
		return nil,err
	}

	defer res.Body.Close()

	if res.StatusCode < 200 || res.StatusCode > 299 {
		return nil,fmt.Errorf("unexpected status code: %d %s",res.StatusCode,res.Status)
	}

	data,err := io.ReadAll(res.Body)
	if err != nil {
		return nil,err
	}

	var result RSSFeed
	err = xml.Unmarshal(data,&result)
	if err != nil {
		return nil,err
	}

	result.Channel.Title = html.UnescapeString(result.Channel.Title)
	result.Channel.Description = html.UnescapeString(result.Channel.Description)

	for i := range result.Channel.Item {
      result.Channel.Item[i].Title = html.UnescapeString(result.Channel.Item[i].Title)
	  result.Channel.Item[i].Description = html.UnescapeString(result.Channel.Item[i].Description)
	}

	return &result,nil
}

func handleAggCommand(s *state,cmd command) error {
   if len(cmd.arguments) < 1 {
	return fmt.Errorf("requires feedUrl to fetch feed")
   }
	var time_between_reqs = cmd.arguments[0]
    
  timeBetweenReqs,_ := time.ParseDuration(time_between_reqs)
  ticker := time.NewTicker(timeBetweenReqs)

  for ; ; <- ticker.C {
	fmt.Printf("Collecting feeds every %v\n",timeBetweenReqs)
    err := ScrapeFeeds(s)
	if err != nil {
		fmt.Errorf("Error: %v\n",err)
		break
	}
  }

 return nil
}

func handleAddFeed(s *state,cmd command,User database.User) error {
	if len(cmd.arguments) < 1 {
		return fmt.Errorf("requires feed name\n")
	} else if len(cmd.arguments) < 2 {
		return fmt.Errorf("requires feedURL")
	}

	var CreateFeedParams = database.CreateFeedParams{
	 CreatedAt: time.Now(),
	 UpdatedAt: time.Now(),
     Name: cmd.arguments[0],
	 Url: strings.ToLower(cmd.arguments[1]),
	 UserID: User.ID,
	}

	feed,err := s.queries.CreateFeed(context.Background(),CreateFeedParams)
	if err != nil {
		return err
	}

    var createFeedFollowParams = database.CreateFeedFollowParams{
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		UserID: User.ID,
		FeedID: feed.ID,
	}

	_,err = s.queries.CreateFeedFollow(context.Background(),createFeedFollowParams)
	if err != nil {
		return err
	}

    fmt.Println("Feed Details")
	fmt.Printf("• Id: %s\n",feed.ID)
	fmt.Printf("• Name: %s (%v)\n",feed.Name,feed.CreatedAt)
	fmt.Printf("• Url: %s\n",feed.Url)
	fmt.Printf("• UserId: %s\n",feed.UserID)
	fmt.Printf("• Updated At: %s\n",feed.UpdatedAt)

    return nil
}

func handleGetFeeds(s *state, cmd command) error {
	feeds,err := s.queries.GetFeeds(context.Background())
	if err != nil {
		return err
	}

	fmt.Println("Feeds in Database ")
	for _,f := range feeds {
		fmt.Printf("- %v\n",f.Name)
		fmt.Printf("- %v\n",f.Url)
		fmt.Printf("- %v\n",f.UserName)
	}
	return nil
}

func handleFollowFeed(s *state,cmd command,User database.User) error {
	if len(cmd.arguments) < 1 {
		return fmt.Errorf("requires feedURL to follow\n")
	}

	feedByUrl,err := s.queries.GetFeedByUrl(context.Background(),cmd.arguments[0])
	if err != nil {
		return err
	}

	var createFeedFollowParams = database.CreateFeedFollowParams{
     CreatedAt: time.Now(),
	 UpdatedAt: time.Now(),
     UserID: User.ID,
	 FeedID: feedByUrl.ID,
	}

    feed,err := s.queries.CreateFeedFollow(context.Background(),createFeedFollowParams)
	if err != nil {
		return err
	}

	fmt.Printf("• %v\n",feed.FeedName)
	fmt.Printf("• %v\n",feed.UserName)

	return nil
}

func handleFeedFollowsForUser(s *state,cmd command, User database.User) error{
	feedFollows,err := s.queries.GetFeedFollowsForUser(context.Background(),User.ID)
	if err != nil{
		return err
	}

	for _,f := range feedFollows {
		fmt.Printf("• %v\n",f.FeedName)
	}

	return nil
}

func handleUnfollowFeed(s *state,cmd command, User database.User) error {
	if len(cmd.arguments) < 1 {
		return fmt.Errorf("require feedUrl to unfollow")
	}

	feed,err := s.queries.GetFeedByUrl(context.Background(),cmd.arguments[0])
	if err != nil {
		return err
	}

	var unfollowFeedParams = database.UnfollowFeedParams{
		FeedID:feed.ID,
		UserID: User.ID,
	}

	err = s.queries.UnfollowFeed(context.Background(),unfollowFeedParams)
	if err != nil {
		return err
	}

	fmt.Printf("feed Unfollowed successfully🎊")
	return nil
}

func ScrapeFeeds(s *state) error {
	feedToFetch,err := s.queries.GetNextFeedToFetch(context.Background(),1)
	if err != nil {
		return err
	}

	err = s.queries.MarkFeedFetched(context.Background(),feedToFetch.ID)
	if err != nil {
		return err
	}
	fmt.Printf("Marked feed: %s, as fetched\n",feedToFetch.Name)

  res,err := fetchFeed(context.Background(),feedToFetch.Url)
  if err != nil {
	return err
  }

  fmt.Printf("should print result now\n")

   fmt.Printf("• %s\n",res.Channel.Title)

	for _,item := range res.Channel.Item {
		fmt.Printf("• %s (%s)\n",item.Title,item.PubDate)
	}

  return nil
}