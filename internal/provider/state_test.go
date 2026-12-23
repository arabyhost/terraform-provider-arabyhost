package provider

import (
	"fmt"

	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

type terraformState = terraform.State

// holds checks how many records the API has after an apply.
func (f *fakeAPI) holds(count int) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if len(f.records) != count {
		return fmt.Errorf("the API holds %d records, not %d", len(f.records), count)
	}

	return nil
}
