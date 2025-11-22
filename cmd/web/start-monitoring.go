package main

type job struct {
	HostServiceID int
}

func (j job) Run() {

}

func startMonitoring() {
	if preferenceMap["monitoring_live"] == "1" {
		data := make(map[string]string)
		data["message"] = "starting"

		//trigger a message to broadbast to all clients that app is starting to monitor

		//get all of the services that we want to monitor 

		// range through the services

			//get the schedule uint and number

			//createh a job

			// save the id of the job so we can start/stop it 

			// broadcast over websockets the fact that the service is scheduled 

		// end range 
	}
}
