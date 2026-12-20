package provider

import (
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/config"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// From Kubernetes random suffixes.
const letterBytes = "bcdfghjklmnpqrstvwxz2456789"

func randomSuffix(n int) string {
	b := make([]byte, n)
	for i := range b {
		b[i] = letterBytes[rand.Intn(len(letterBytes))]
	}
	return string(b)
}

func withSuffix(name string) string {
	nameAndCli := fmt.Sprintf("%s-terraform", name)
	if cliPath := os.Getenv("TF_ACC_TERRAFORM_PATH"); cliPath != "" {
		nameAndCli = fmt.Sprintf("%s-%s", name, filepath.Base(cliPath))
	}

	job := os.Getenv("GITHUB_JOB")
	runNumber := os.Getenv("GITHUB_RUN_NUMBER")
	runAttempt := os.Getenv("GITHUB_RUN_ATTEMPT")
	if runNumber != "" && runAttempt != "" {
		return fmt.Sprintf("%s-github-%s-%s.%s", nameAndCli, job, runNumber, runAttempt)
	}

	randStr := randomSuffix(8)

	if os.Getenv("CI") != "" {
		return fmt.Sprintf("%s-ci-%s", nameAndCli, randStr)
	}

	return fmt.Sprintf("%s-%s", nameAndCli, randStr)
}

func TestAccBucketResource_crud(t *testing.T) {
	bucket_name := withSuffix("bucket-crud")
	variables := map[string]config.Variable{
		"bucket_name": config.StringVariable(bucket_name),
	}

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				ConfigFile:      config.StaticFile("testdata/bucket_crud.tf"),
				ConfigVariables: variables,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("objsto_bucket.this", "bucket", bucket_name),
					resource.TestCheckResourceAttr("objsto_object.this", "content_type", "application/json"),
				),
			},
			{
				ConfigFile:                           config.StaticFile("testdata/bucket_crud.tf"),
				ConfigVariables:                      variables,
				ResourceName:                         "objsto_bucket.this",
				ImportState:                          true,
				ImportStateId:                        bucket_name,
				ImportStateVerifyIdentifierAttribute: "bucket",
				ImportStateVerify:                    true,
			},
			{
				ConfigFile:        config.StaticFile("testdata/bucket_crud.tf"),
				ConfigVariables:   variables,
				ResourceName:      "objsto_object.this",
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				ConfigFile:      config.StaticFile("testdata/bucket_crud_error.tf"),
				ConfigVariables: variables,
				ExpectError:     regexp.MustCompile("BucketNotEmpty"),
			},
			{
				ConfigFile: config.StaticFile("testdata/bucket_crud.tf"),
				ConfigVariables: map[string]config.Variable{
					"bucket_name":         config.StringVariable(bucket_name),
					"object_message":      config.StringVariable("Hello from last test step!"),
					"object_content_type": config.StringVariable("text/plain"),
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("objsto_object.this", "content_type", "text/plain"),
				),
			},
		},
	})
}

func TestAccBucketResource_objectDefaultContentType(t *testing.T) {
	bucket_name := withSuffix("object-content-type")
	variables := func(message string, contentType config.Variable) map[string]config.Variable {
		return map[string]config.Variable{
			"bucket_name":    config.StringVariable(bucket_name),
			"object_key":     config.StringVariable("hello"), // No file extension to guess the content type from.
			"object_message": config.StringVariable(message),
			// A nil variable is null, which omits the content type.
			"object_content_type": contentType,
		}
	}
	notJSON := resource.TestCheckResourceAttrWith("objsto_object.this", "content_type", func(value string) error {
		if value == "application/json" {
			return fmt.Errorf("expected content_type to be the service-assigned default, got %s", value)
		}
		return nil
	})

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				ConfigFile:      config.StaticFile("testdata/bucket_crud.tf"),
				ConfigVariables: variables("Hello objsto!", nil),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrSet("objsto_object.this", "content_type"),
					notJSON,
				),
			},
			{
				// Refresh and plan again to verify that the saved content type is consistent.
				ConfigFile:      config.StaticFile("testdata/bucket_crud.tf"),
				ConfigVariables: variables("Hello objsto!", nil),
				PlanOnly:        true,
			},
			{
				ConfigFile:      config.StaticFile("testdata/bucket_crud.tf"),
				ConfigVariables: variables("Hello objsto!", config.StringVariable("application/json")),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("objsto_object.this", "content_type", "application/json"),
				),
			},
			{
				// Omitting the content type and changing the content uploads the object without content type.
				ConfigFile:      config.StaticFile("testdata/bucket_crud.tf"),
				ConfigVariables: variables("Hello again!", nil),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrSet("objsto_object.this", "content_type"),
					notJSON,
				),
			},
			{
				ConfigFile:      config.StaticFile("testdata/bucket_crud.tf"),
				ConfigVariables: variables("Hello again!", nil),
				PlanOnly:        true,
			},
		},
	})
}
