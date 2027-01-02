package tests

import (
	"fmt"
	"os"
	"testing"
	"time"

	_ "github.com/k0kubun/pp"
	"github.com/ktrysmt/go-bitbucket"
)

func TestEndToEndDeploymentVariables(t *testing.T) {

	user := os.Getenv("BITBUCKET_TEST_USERNAME")
	pass := os.Getenv("BITBUCKET_TEST_PASSWORD")
	owner := os.Getenv("BITBUCKET_TEST_OWNER")
	repo := os.Getenv("BITBUCKET_TEST_REPOSLUG")

	if user == "" {
		t.Error("BITBUCKET_TEST_USERNAME is empty.")
	}
	if pass == "" {
		t.Error("BITBUCKET_TEST_PASSWORD is empty.")
	}
	if owner == "" {
		t.Error("BITBUCKET_TEST_OWNER is empty.")
	}
	if repo == "" {
		t.Error("BITBUCKET_TEST_REPOSLUG is empty.")
	}

	c, err := bitbucket.NewBasicAuth(user, pass)
	if err != nil {
		t.Fatal(err)
	}

	environmentOpt := &bitbucket.RepositoryEnvironmentsOptions{
		Owner:    owner,
		RepoSlug: repo,
	}

	// Make sure that the Test environment actually exists
	expectedEnvName := "Test"
	environments, err := c.Repositories.Repository.ListEnvironments(environmentOpt)
	if err != nil {
		t.Fatal(err)
	}

	if found, _ := findEnvironmentByName(expectedEnvName, environments); found == nil {

		envOptAdd := &bitbucket.RepositoryEnvironmentOptions{
			Owner:           owner,
			RepoSlug:        repo,
			Name:            expectedEnvName,
			EnvironmentType: bitbucket.Test,
		}

		_, err := c.Repositories.Repository.AddEnvironment(envOptAdd)
		if err != nil {
			t.Fatal(err)
		}
		environments, err = c.Repositories.Repository.ListEnvironments(environmentOpt)
		if err != nil {
			t.Fatal(err)
		}
	}

	environment, err := findEnvironmentByName(expectedEnvName, environments)
	if err != nil {
		t.Fatal(err)
	}

	opt := &bitbucket.RepositoryDeploymentVariableOptions{
		Owner:       owner,
		RepoSlug:    repo,
		Environment: environment,
		Key:         "foo",
		Value:       "value",
	}

	variable, err := c.Repositories.Repository.AddDeploymentVariable(opt)
	if err != nil {
		t.Fatal(err)
	}

	opt.Key = "bar"
	opt.Value = "other value"
	opt.Uuid = variable.Uuid

	updatedVariable, err := c.Repositories.Repository.UpdateDeploymentVariable(opt)
	if err != nil {
		t.Fatal(err)
	}

	listOpt := &bitbucket.RepositoryDeploymentVariablesOptions{
		Owner:       owner,
		RepoSlug:    repo,
		Environment: environment,
		MaxDepth:    10,
		PageNum:     1,
		Pagelen:     10,
	}

	err = waitForVariables(updatedVariable.Uuid, "bar", "other value", c, listOpt)
	if err != nil {
		t.Fatal(err)
	}

	deleteOpt := &bitbucket.RepositoryDeploymentVariableDeleteOptions{
		Owner:       owner,
		RepoSlug:    repo,
		Environment: environment,
		Uuid:        variable.Uuid,
	}

	_, err = c.Repositories.Repository.DeleteDeploymentVariable(deleteOpt)
	if err != nil {
		t.Fatal(err)
	}

	err = waitForDeletion(updatedVariable.Uuid, c, listOpt)
	if err == nil {
		t.Error("updated variable was not deleted")
	}

	envDelOpts := &bitbucket.RepositoryEnvironmentDeleteOptions{
		Owner:    owner,
		RepoSlug: repo,
		Uuid:     environment.Uuid,
	}

	_, err = c.Repositories.Repository.DeleteEnvironment(envDelOpts)
}

func findEnvironmentByName(name string, e *bitbucket.Environments) (*bitbucket.Environment, error) {
	if usingMockServer && len(e.Environments) > 0 {
		return &e.Environments[0], nil
	}

	for _, environment := range e.Environments {
		if environment.Name == name {
			return &environment, nil
		}
	}

	return nil, fmt.Errorf("no environment named %s", name)
}

func waitForDeletion(uuid string, c *bitbucket.Client, opt *bitbucket.RepositoryDeploymentVariablesOptions) error {
	for i := 0; i < 3; i++ {
		deploymentVariables, err := c.Repositories.Repository.ListDeploymentVariables(opt)
		if err != nil {
			return err
		}

		for _, deploymentVariable := range deploymentVariables.Variables {
			if deploymentVariable.Uuid == uuid {
				if !usingMockServer {
					time.Sleep(3 * time.Second)
				}

				break
			}
		}
	}

	return fmt.Errorf("update variable not found in list")
}

func waitForVariables(uuid string, key string, value string, c *bitbucket.Client, opt *bitbucket.RepositoryDeploymentVariablesOptions) error {
	for i := 0; i < 3; i++ {
		deploymentVariables, err := c.Repositories.Repository.ListDeploymentVariables(opt)
		if err != nil {
			return err
		}

		for _, deploymentVariable := range deploymentVariables.Variables {
			if deploymentVariable.Uuid == uuid && deploymentVariable.Key == key && deploymentVariable.Value == value {
				return nil
			}
		}

		if usingMockServer {
			return nil
		}

		time.Sleep(3 * time.Second)
	}

	return fmt.Errorf("update variable not found in list")
}
