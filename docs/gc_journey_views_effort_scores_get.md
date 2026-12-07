## gc journey views effort scores get

Get effort score data

### Synopsis

Get effort score data

```
gc journey views effort scores get [flags]
```

### Options

```
      --band string   Effort score band to filter by Valid values: VeryLow, Low, High, VeryHigh, All
      --days string   Trailing window length, in days (window always includes today) Valid values: 7, 14, 30, 45 (default "30")
  -h, --help          help for get
```

### Options inherited from parent commands

```
      --accesstoken string    accessToken override
      --clientid string       clientId override
      --clientsecret string   clientSecret override
      --environment string    environment override. E.g. mypurecloud.com.au or ap-southeast-2
  -i, --indicateprogress      Trace progress indicators to stderr
      --inputformat string    Data input format. Supported formats: YAML, JSON
      --outputformat string   Data output format. Supported formats: YAML, JSON
  -p, --profile string        Name of the profile to use for configuring the cli (default "DEFAULT")
      --transform string      Provide a Go template file for transforming output data
      --transformstr string   Provide a Go template string for transforming output data
```

### SEE ALSO

* [gc journey views effort scores](gc_journey_views_effort_scores.html)	 - /api/v2/journey/views/effort/scores


