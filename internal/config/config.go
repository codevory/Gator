package config

import (
	"os"
	"encoding/json"
	"fmt"
	"path/filepath"
)

type Config struct {
 DBurl string `json:"db_url"`
 User string `json:"current_user_name"`
}


func(c *Config) SetUser(user string) error {
	var fileName, fileNameErr = getConfigFilePath()
	if fileNameErr != nil {
		return fileNameErr
	}

	c.User = user 
	myData,err := json.Marshal(c)
	if err != nil {
		return err
	}
    
	err = writeToFile(fileName,myData)

	if err != nil {
		return err
	}

	return nil
}

func Read() (Config,error){
	var fileName, fileNameErr = getConfigFilePath()
  if fileNameErr != nil {
	return Config{},fileNameErr
  }

  fileData,err := os.ReadFile(fileName)
  if err != nil {
	return Config{},err
  }
  
  var userData Config

  err = json.Unmarshal(fileData,&userData)
  if err != nil {
	return Config{},err
  }
  return userData,nil
} 

const configFileName = ".gatorconfig.json"

func getConfigFilePath()(string ,error){
	userHomeDir,err := os.UserHomeDir()
	if err != nil {
		return "",fmt.Errorf("Failed to get 'user Home Diretory'")
	}

    return filepath.Join(userHomeDir,configFileName),nil
}

func writeToFile(fileName string,data []byte) error {
	if fileName == "" {
		return fmt.Errorf("invalid file path")
	}

	err := os.WriteFile(fileName,data,0664)
	if err != nil {
		return err
	}

	return nil
}