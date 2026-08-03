package state

type EmailServiceState string

const (
	Requested    EmailServiceState = "Requested"
	Provisioning EmailServiceState = "Provisioning"
	Deploying    EmailServiceState = "Deploying"
	Initializing EmailServiceState = "Initializing"
	Running      EmailServiceState = "Running"
	Healthy      EmailServiceState = "Healthy"
	Updating     EmailServiceState = "Updating"
	Scaling      EmailServiceState = "Scaling"
	BackingUp    EmailServiceState = "BackingUp"
	Restoring    EmailServiceState = "Restoring"
	Deleting     EmailServiceState = "Deleting"
	Deleted      EmailServiceState = "Deleted"
	Failed       EmailServiceState = "Failed"
)

func CanTransition(from EmailServiceState, to EmailServiceState) bool {
	if from == to {
		return true
	}
	allowed := map[EmailServiceState][]EmailServiceState{
		Requested:    {Provisioning, Deleting, Failed},
		Provisioning: {Deploying, Failed},
		Deploying:    {Initializing, Failed},
		Initializing: {Running, Failed},
		Running:      {Healthy, Updating, Scaling, BackingUp, Restoring, Deleting, Failed},
		Healthy:      {Updating, Scaling, BackingUp, Restoring, Deleting, Failed},
		Updating:     {Running, Healthy, Failed},
		Scaling:      {Running, Healthy, Failed},
		BackingUp:    {Running, Healthy, Failed},
		Restoring:    {Running, Healthy, Failed},
		Deleting:     {Deleted, Failed},
		Failed:       {Provisioning, Deleting},
	}
	for _, candidate := range allowed[from] {
		if candidate == to {
			return true
		}
	}
	return false
}
