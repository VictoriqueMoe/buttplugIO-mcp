package mock

const (
	Dolce = `"0":{"DeviceName":"Lovense Dolce","DeviceIndex":0,"DeviceMessageTimingGap":100,"DeviceFeatures":{
		"0":{"FeatureIndex":0,"FeatureDescription":"","Output":{"Vibrate":{"Value":[0,20]}}},
		"1":{"FeatureIndex":1,"FeatureDescription":"","Output":{"Vibrate":{"Value":[0,20]}}},
		"2":{"FeatureIndex":2,"FeatureDescription":"battery Level","Input":{"Battery":{"Value":[[0,100]],"Command":["Read"]}}}}}`

	Stroker = `"1":{"DeviceName":"Test Stroker","DeviceIndex":1,"DeviceMessageTimingGap":0,"DeviceFeatures":{
		"0":{"FeatureIndex":0,"FeatureDescription":"Stroke","Output":{"Position":{"Value":[0,100]},"HwPositionWithDuration":{"Value":[0,100],"Duration":[0,100000]}}},
		"1":{"FeatureIndex":1,"FeatureDescription":"Squeeze","Input":{"Pressure":{"Value":[[0,65535]],"Command":["Subscribe"]}}}}}`

	Everything = `"2":{"DeviceName":"Test Everything","DeviceDisplayName":"Everything Toy","DeviceIndex":2,"DeviceMessageTimingGap":0,"DeviceFeatures":{
		"0":{"FeatureIndex":0,"FeatureDescription":"Spin","Output":{"Rotate":{"Value":[-20,20]}}},
		"1":{"FeatureIndex":1,"FeatureDescription":"Thrust","Output":{"Oscillate":{"Value":[0,20]}}},
		"2":{"FeatureIndex":2,"FeatureDescription":"Squeeze","Output":{"Constrict":{"Value":[0,10]}}},
		"3":{"FeatureIndex":3,"FeatureDescription":"Squirt","Output":{"Spray":{"Value":[0,1]}}},
		"4":{"FeatureIndex":4,"FeatureDescription":"Heat","Output":{"Temperature":{"Value":[-10,10]}}},
		"5":{"FeatureIndex":5,"FeatureDescription":"Light","Output":{"Led":{"Value":[0,5]}}},
		"6":{"FeatureIndex":6,"FeatureDescription":"Signal","Input":{"Rssi":{"Value":[[-100,0]],"Command":["Read"]}}},
		"7":{"FeatureIndex":7,"FeatureDescription":"Button","Input":{"Button":{"Value":[[0,1]],"Command":["Subscribe"]}}}}}`
)
