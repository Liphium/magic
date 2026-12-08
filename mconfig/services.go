package mconfig

import (
	"context"
	"sync"

	"github.com/moby/moby/client"
)

// An instruction to do something with a container.
//
// This is used by Magic to for example tell database providers to clear their databases.
type Instruction string

const (
	// InstructionDropTables drops all tables in all databases (e.g. PostgreSQL, Redis) leaving nothing behind.
	InstructionDropTables Instruction = "database:drop_tables"

	// InstructionClearTables clears all tables in all databases (e.g. PostgreSQL, Redis) while leaving the schema intact (for Redis the instruction completely deletes everything since there is no schema).
	InstructionClearTables Instruction = "database:clear_tables"

	// InstructionClearFiles clears only file/object storage on a service (e.g. S3-accessible buckets), leaving databases and caches untouched.
	InstructionClearFiles Instruction = "files:clear"

	// InstructionReset resets a service to a clean initial state (e.g. dropping tables, flushing caches, clearing files) without recreating the container.
	InstructionReset Instruction = "service:reset"
)

// A service driver is a manager for containers running a particular service image.
//
// That can be databases or literally anything you could imagine. It provides a unified interface for Magic to be able to properly control those Docker containers.
type ServiceDriver interface {
	GetUniqueId() string

	// Should return the ports required to be exposed to the host (e.g. 5432/tcp).
	GetRequiredPorts() []string

	// Should return the image. Magic will pull it automatically.
	GetImage() string

	// Create a new container for this type of service
	CreateContainer(ctx context.Context, c *client.Client, a ContainerAllocation) (string, error)

	// This method should check if the container with the id is healthy for this service
	IsHealthy(ctx context.Context, c *client.Client, container ContainerInformation) (bool, error)

	// Called to initialize the container when it is healthy
	Initialize(ctx context.Context, c *client.Client, container ContainerInformation) error

	// An instruction sent down from Magic to potentially do something with the container (not every service has to handle every instruction).
	//
	// When implementing, please look into the instructions you can support.
	HandleInstruction(ctx context.Context, c *client.Client, container ContainerInformation, instruction Instruction) error

	// For creating a new instance of the service driver with the loaded data
	Load(data string) (ServiceDriver, error)

	// Save the current data of the service driver into string form (will be persisted in the plan)
	Save() (string, error)
}

// All things required to create a service container
type ContainerAllocation struct {
	Name  string `json:"name"`
	Ports []uint `json:"ports"`
}

type ContainerInformation struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Ports []uint `json:"ports"`
}

// Service registry for making sure all of the services can be created from their unique IDs (important for instruction calling outside of the main process).
//
// Service (string) -> Service Driver
var serviceRegistry *sync.Map = &sync.Map{}

// Register a service driver for instruction calling (THIS IS NOT THE DRIVER ACTUALLY USED TO CREATE YOUR DATABASES, DO NOT USE OUTSIDE OF MAGIC INTERNALLY)
func RegisterDriver(driver ServiceDriver) {
	serviceRegistry.Store(driver.GetUniqueId(), driver)
}

// Get a service driver by its unique id (THIS IS NOT THE DRIVER ACTUALLY USED TO CREATE YOUR DATABASES, DO NOT USE OUTSIDE OF MAGIC INTERNALLY)
func GetDriver(serviceId string) (ServiceDriver, bool) {
	obj, ok := serviceRegistry.Load(serviceId)
	if !ok {
		return nil, false
	}
	return obj.(ServiceDriver), true
}
