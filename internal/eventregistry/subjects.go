package eventregistry

// --- Template (example subjects — replace with your service's actual events) ---
const (
	TemplateResourceCreated = "template.v1.resource.created"
	TemplateResourceUpdated = "template.v1.resource.updated"
	TemplateResourceDeleted = "template.v1.resource.deleted"
)

var knownSubjects = map[string]struct{}{
	TemplateResourceCreated: {},
	TemplateResourceUpdated: {},
	TemplateResourceDeleted: {},
}
