package main

import (
  "context"
  "fmt"

  compute "cloud.google.com/go/compute/apiv1"
  "google.golang.org/api/iterator"
  computepb "google.golang.org/genproto/googleapis/cloud/compute/v1"
)

func main() {
  // projectId := "disco-glass-457216-h1"
  // zone := "us-central1-a"
  ctx := context.Background()
  instancesClient, err := compute.NewInstancesRESTClient(ctx)
  if err != nil {
    fmt.Printf("NewInstancesRESTClient: %v", err)
  }
  defer instancesClient.Close()

  req := &computepb.ListInstancesRequest{
    Project: projectId,
    Zone:    zone,
  }

  it := instancesClient.List(ctx, req)
  fmt.Printf("Instances found in zone %s:\n", zone)
  for {
    instance, err := it.Next()
    if err == iterator.Done {
      break
    }
    if err != nil {
      fmt.Printf("err: %v\n", err)
      break
    }
    fmt.Printf("- %s %s\n", instance.GetName(), instance.GetMachineType())
  }
}
