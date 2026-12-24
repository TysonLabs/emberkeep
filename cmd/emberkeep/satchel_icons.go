package main

import _ "embed"

// The Herb Satchel's slot pictures (#468), drawn by cmd/skillicons.
var (
	//go:embed art/seed_toss_48.png
	seedTossPNG []byte
	//go:embed art/tea_time_48.png
	teaTimePNG []byte
	//go:embed art/quick_sip_48.png
	quickSipPNG []byte
	//go:embed art/stinky_cloud_48.png
	stinkyCloudPNG []byte
	//go:embed art/vine_hug_48.png
	vineHugPNG []byte
	//go:embed art/big_bloom_48.png
	bigBloomPNG []byte
)
