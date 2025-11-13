package validate

import "context"

// InstanceFamilyValidator validates instance families for a specific cloud region.
//
// This interface defines a contract for validating instance families without
// coupling this package to any specific cloud provider or implementation.
// Different implementations can be provided (AWS, Azure, mock for testing, etc.)
//
// The validator is region-aware at construction time, not validation time.
// This design makes the interface simpler and more idiomatic:
//   - Region configuration happens once when creating the validator
//   - Each validation call doesn't need to specify the region
//   - Implementation details (like which region) are encapsulated
type InstanceFamilyValidator interface {
	// ValidateInstanceFamily checks if the given instance family exists in the validator's configured region.
	//
	// Parameters:
	//   - ctx: Context for cancellation and timeouts
	//   - family: The instance family name (e.g., "m5", "t3", "c5" for AWS)
	//
	// Returns:
	//   - exists: true if the instance family exists in the configured region, false otherwise
	//   - error: any error encountered during validation (network issues, API errors, etc.)
	//
	// Example:
	//   validator := aws.NewEC2InstanceFamilyValidator(awsConfig) // awsConfig contains region
	//   exists, err := validator.ValidateInstanceFamily(ctx, "m5")
	//   if err != nil {
	//       // Handle error (e.g., network failure)
	//   }
	//   if !exists {
	//       // Instance family doesn't exist in the validator's region
	//   }
	ValidateInstanceFamily(ctx context.Context, family string) (exists bool, err error)
}
