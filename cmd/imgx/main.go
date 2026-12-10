package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"math"
	"net/http"
	"os"
	"strconv"
	"strings"
)

// Struct to handle the image and max-size text
type Config struct {
	Image, MaxSize, Name, Tag, Registry, Repository, Host, Realm, Service, Scope string
	// add bytes field of type int64 to store bytes
	Bytesval int64
}

// Struct to handle Token
type TokenResponse struct {
	Token string `json:"token"`
}

// Struct to handle platform - os and architecture
type Platform struct {
	Os, Architecture string
}

// Struct to handle Entry - mediaType, Digest, Size and Platform
type Entry struct {
	MediaType, Digest string
	Size              int64
	Platform          Platform
}

// Struct to hanlde index - manifests[]
type Index struct {
	Manifests []Entry
}

// Struct to handle manifest
type Manifest struct {
	Config Entry
	Layers []Entry
}

// usage function taking writer - caller picks stderr or stdout
func usage(writer io.Writer) {
	fmt.Fprintln(writer, "A tool to analyze images without running docker daemon")
	fmt.Fprintln(writer, "Available commands: ")
	fmt.Fprintln(writer, "analyze        Analyze the image directly from the registry")
	fmt.Fprintln(writer, "imgx analyze IMAGE-NAME [--flag]")
	fmt.Fprintln(writer, "Flags of analyze available at: imgx analyze -h")
}

func main() {
	// first length check to check if length os.Args is less than 2 then stderror and print usage and exit 1
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "Inadequate number of commands passed, Check:")
		usage(os.Stderr)
		os.Exit(1)
	}
	// switch on os.Args[1] to check the command used analyze, --help or anything else
	switch os.Args[1] {

	// case analyze
	case "analyze":
		// second length check that len of os.Args less than 3 and if error stderr and exit 1, else Args[2] is image
		if len(os.Args) < 3 {
			fmt.Fprintln(os.Stderr, "Image needed, Please give an image to check")
			os.Exit(1)
		}
		var cfg Config
		// flag set to make it possible to only use the flag that are defined in main func and --max-size as text in struct
		analyzeCmd := flag.NewFlagSet("analyze", flag.ExitOnError)
		// update so that the flag is stored as stdout
		analyzeCmd.SetOutput(os.Stdout)
		// variables for Analyze Cmd
		cfg.Image = os.Args[2]
		analyzeCmd.StringVar(&cfg.MaxSize, "max-size", "", "To define the max size")
		//check if Args[2] is -h or --help
		if (os.Args[2] == "-h") || (os.Args[2] == "--help") {
			// if it is then parse from Args[2:]
			analyzeCmd.Parse(os.Args[2:])
		}
		// check if Args[2] starts with -
		if strings.HasPrefix(os.Args[2], "-") {
			// exit 1 and print please provide a valid image
			fmt.Fprintln(os.Stderr, "Please provide a valid image")
			os.Exit(1)
		}
		// check where the last colon is and then
		colonLoc := strings.LastIndex(os.Args[2], ":")
		colonVal := os.Args[2][colonLoc+1:]
		// no colon then all name and no tag which is not a bug as its tag will be added as latest later
		if colonLoc == -1 {
			cfg.Name = os.Args[2]
		} else {
			// if there is / then all the value is just name and no tag is there
			if strings.Contains(colonVal, "/") {
				cfg.Name = os.Args[2]
			} else {
				// if there is no / after colon then after colon is tag and before is name so name then tag
				cfg.Name = os.Args[2][0:colonLoc]
				cfg.Tag = os.Args[2][colonLoc+1:]
			}
		}
		// parse Args[3:] to feed the print
		analyzeCmd.Parse(os.Args[3:])
		// find if any extra-word is there that is not a flag and stderr with extra word and exit 1
		unsedVal := analyzeCmd.Args()
		if len(unsedVal) > 0 {
			fmt.Fprintln(os.Stderr, "unexpected word after the image:", unsedVal[0], "(only flags may follow it)")
			os.Exit(1)
		}
		// check if max-size is empty then the value is max of int64
		if len(cfg.MaxSize) == 0 {
			cfg.Bytesval = math.MaxInt64
		} else {
			var unitVar int64 = 1
			var cutoffVal string = cfg.MaxSize
			// define var fraction =0 and divisor = 1 as without . the formula will be still applicable
			var fraction int64 = 0
			var divisor int64 = 1
			// check whether the string contains any - and if does then stderr and exit 1
			if strings.Contains(cutoffVal, "-") {
				fmt.Fprintln(os.Stderr, "Error: The max-size value contains -")
				os.Exit(1)
			}
			// check if there is any suffix store the unit in a variable and if its there cut it
			if strings.HasSuffix(cutoffVal, "MB") {
				// if unit is MB then unit =1000 x1000
				unitVar = 1000 * 1000
				cutoffVal = strings.TrimSuffix(cutoffVal, "MB")
			}
			if strings.HasSuffix(cutoffVal, "MiB") {
				// if unit is MiB then unit =1024 x1024
				unitVar = 1024 * 1024
				cutoffVal = strings.TrimSuffix(cutoffVal, "MiB")
			}
			if strings.HasSuffix(cutoffVal, "GB") {
				// if unit is GB then unit =1000 x1000 x 1000
				unitVar = 1000 * 1000 * 1000
				cutoffVal = strings.TrimSuffix(cutoffVal, "GB")
			}
			if strings.HasSuffix(cutoffVal, "GiB") {
				// if unit is GiB then unit =1024 x1024x 1024
				unitVar = 1024 * 1024 * 1024
				cutoffVal = strings.TrimSuffix(cutoffVal, "GiB")
			}
			// split cutoff into whole and fraction by using Cut which will consider words before . as whole and after as fraction
			wholeVal, fracText, cutVal := strings.Cut(cutoffVal, ".")
			// no dot means an empty fraction, and ParseInt fails on empty textn
			if cutVal {
				var fractionErr error
				// use = as := will lead to shadowing and create new fraction inside if{}
				fraction, fractionErr = strconv.ParseInt(fracText, 10, 64)
				if fractionErr != nil {
					fmt.Fprintln(os.Stderr, "Error in Fraction conversion:", fractionErr)
					os.Exit(1)
				}
			}
			// parse int what is left and if error then stderr with exit 1
			byteInt, byteErr := strconv.ParseInt(wholeVal, 10, 64)
			// check if whole > biggest / unit           ->  reject stderr and exit 1
			if byteInt > math.MaxInt64/unitVar {
				fmt.Fprintln(os.Stderr, "--max-size value is too large")
				os.Exit(1)
			}
			// check if fraction > biggest / unit        ->  reject stderr and exit 1
			if fraction > math.MaxInt64/unitVar {
				fmt.Fprintln(os.Stderr, "--max-size value is too large")
				os.Exit(1)
			}
			// use loop to multiply divisor by 10 for each digit in fraction
			for i := 0; i < len(fracText); i++ {
				divisor = divisor * 10
			}
			// if a = whole x unit,  b = fraction x unit / divisor then
			wholeUnit := byteInt * unitVar
			fracUnit := fraction * unitVar / divisor
			// check a > biggest - b                  ->  reject stderr and exit 1
			if wholeUnit > math.MaxInt64-fracUnit {
				fmt.Fprintln(os.Stderr, "--max-size value is too large")
				os.Exit(1)
			}
			// check if remainder is there and if it is then BytesVal+1 else as it is
			remainderVal := fraction * unitVar % divisor
			// multiply before divide as divide will lose the value for some values like 5/10 will be 0
			cfg.Bytesval = wholeUnit + fracUnit
			if remainderVal > 0 {
				// check if  bytes > biggest - 1  -> stderr reject and exit 1
				if cfg.Bytesval > math.MaxInt64-1 {
					fmt.Fprintln(os.Stderr, "--max-size value is too large")
					os.Exit(1)
				}
				cfg.Bytesval = cfg.Bytesval + 1
			}
			if byteErr != nil {
				// if anything else then it fails with stderr and exit
				fmt.Fprintln(os.Stderr, "Please provide a valid --max-size value")
				os.Exit(1)
			}
		}
		// cut cfg.Name at first /
		beforeSlash, afterSlash, hasSlash := strings.Cut(cfg.Name, "/")
		// No / then the registry is docker.io and repo is whole name
		if !hasSlash {
			cfg.Registry = "docker.io"
			cfg.Repository = cfg.Name
		} else {
			// A / and first part has . or : or localhost that part is registry and rest is repository
			if strings.Contains(beforeSlash, ".") || strings.Contains(beforeSlash, ":") || beforeSlash == "localhost" {
				cfg.Registry = beforeSlash
				cfg.Repository = afterSlash
			} else {
				// A / but first part test fails then registry is docker.io and repo is whole name
				cfg.Registry = "docker.io"
				cfg.Repository = cfg.Name
			}
		}
		if cfg.Registry == "docker.io" && !strings.Contains(cfg.Repository, "/") {
			// Registry docker.io and no / in repo: use library/ in front
			cfg.Repository = "library/" + cfg.Repository
		}
		if cfg.Tag == "" {
			// if tag empty then use latest
			cfg.Tag = "latest"
		}
		if cfg.Registry == "docker.io" {
			// if registry is docker.io then API is registry-1.docker.io and for all other same as registry
			cfg.Host = "registry-1.docker.io"
		} else {
			cfg.Host = cfg.Registry
		}

		// build the url: https:// + host + /v2/ + repository + /manifests/ + tag
		requestURL := "https://" + cfg.Host + "/v2/" + cfg.Repository + "/manifests/" + cfg.Tag
		// send a request to url
		reqResp, reqErr := http.Get(requestURL)
		//if an error, nothing answered then stderr and exit 1 with message naming registry
		if reqErr != nil {
			fmt.Fprintln(os.Stderr, "Cannot reach registry", cfg.Registry, "Error:", reqErr)
			os.Exit(1)
		}
		// no error then arrange for response body to be closed
		defer reqResp.Body.Close()
		// print max-size and exit 0
		fmt.Println("Max Size:", cfg.MaxSize)
		// print name, registry, repo, tag and host
		fmt.Println("Name:", cfg.Name)
		fmt.Println("Registry:", cfg.Registry)
		fmt.Println("Repository:", cfg.Repository)
		fmt.Println("Tag:", cfg.Tag)
		// print the bytes value
		fmt.Println("Bytes Value:", cfg.Bytesval)
		// Read the www-authenticate header from response
		authVal := reqResp.Header.Get("www-authenticate")
		// Remove Bearer from front
		authTrim := strings.TrimPrefix(authVal, "Bearer ")
		// Split at every commas
		authComma := strings.Split(authTrim, ",")
		for _, authEq := range authComma {
			// For each piece cut at = in a loop
			beforeEq, afterEq, _ := strings.Cut(authEq, "=")
			// Trim the quotes from value
			afterEq = strings.Trim(afterEq, "\"")
			// Name decides the field realm -> Realm, service -> Service and scope -> Scope and store in 3 variable
			switch beforeEq {
			case "realm":
				cfg.Realm = afterEq
			case "service":
				cfg.Service = afterEq
			case "scope":
				cfg.Scope = afterEq
			}
		}
		// Build the URL:realm + `?service=` + service + `&scope=` + scope
		secURL := cfg.Realm + "?service=" + cfg.Service + "&scope=" + cfg.Scope
		// Send request to the URL
		secResp, secErr := http.Get(secURL)
		if secErr != nil {
			// if error then stderr with realm as message and exit 1
			fmt.Fprintln(os.Stderr, "Cannot reach", cfg.Realm, "Error:", secErr)
			os.Exit(1)
		}
		// if no error then arrange the body to be closed
		defer secResp.Body.Close()
		// Read whole body as text
		secBody, secBodErr := io.ReadAll(secResp.Body)
		if secBodErr != nil {
			fmt.Fprintln(os.Stderr, "Reading body failed due to", secBodErr)
			os.Exit(1)
		}
		// create an token variable
		var tokVal TokenResponse
		// decode body bytes into &variable and check error
		jsonErr := json.Unmarshal(secBody, &tokVal)
		// if error then stderr and exit 1
		if jsonErr != nil {
			fmt.Fprintln(os.Stderr, "JSON conversion failed due to", jsonErr)
			os.Exit(1)
		}
		// build get request with request Url
		trip3Req, trip3Err := http.NewRequest("GET", requestURL, nil)
		if trip3Err != nil {
			fmt.Fprintln(os.Stderr, "URL is malformed due to", trip3Err)
			os.Exit(1)
		}
		// set authorization Bearer tokVal.Token
		trip3Req.Header.Set("Authorization", "Bearer "+tokVal.Token)
		// set accept : the four format names, comma-separated - OCI index, OCI manifest, Docker manifest list, Docker manifest
		trip3Req.Header.Set("Accept", "application/vnd.oci.image.index.v1+json, application/vnd.oci.image.manifest.v1+json, application/vnd.docker.distribution.manifest.list.v2+json, application/vnd.docker.distribution.manifest.v2+json")
		// send it through default client an error then stderr and msg naming registry and exit 1
		trip3Resp, trip3RespErr := http.DefaultClient.Do(trip3Req)
		if trip3RespErr != nil {
			fmt.Fprintln(os.Stderr, "Cannot connect to", cfg.Registry, "Error:", trip3RespErr)
			os.Exit(1)
		}
		// no error then defer body close
		defer trip3Resp.Body.Close()
		// print the status
		statusCode := trip3Resp.StatusCode
		switch statusCode {
		// check if status is 404 or Status Not Found then image and tag not found stderr and exit 1
		case 404:
			fmt.Fprintln(os.Stderr, cfg.Name+":"+cfg.Tag+": not found")
			os.Exit(1)
		case 401:
			// check if status is 401 or Status Unauthorized then doesnt exist or is private stderr and exit 1
			fmt.Fprintln(os.Stderr, cfg.Repository, "doesn't exist or is a private repository")
			os.Exit(1)
		// any other status other than 200 then a message with status code and stderr and exit 1
		case 200:
			// Success: Carry on to digest
		default:
			fmt.Fprintln(os.Stderr, "Error due to", statusCode)
			os.Exit(1)
		}

		// read the content-type header from trip3 response
		contentVal := trip3Resp.Header.Get("content-type")
		//declare one shared response variable of the HTTP response pointer type
		var httpResponse *http.Response
		// switch on type
		switch contentVal {
		// index prints an index check line
		case "application/vnd.oci.image.index.v1+json", "application/vnd.docker.distribution.manifest.list.v2+json":
			fmt.Println("This is index case")
			// Read trip3 body
			trip3Body, trip3BodErr := io.ReadAll(trip3Resp.Body)
			// if error then stderr, exit 1
			if trip3BodErr != nil {
				fmt.Fprintln(os.Stderr, "Error in reading trip3 body", trip3BodErr)
				os.Exit(1)
			}
			// decode JSON into index struct
			var indexVal Index
			indJsonErr := json.Unmarshal(trip3Body, &indexVal)
			// if error then stderr and exit 1
			if indJsonErr != nil {
				fmt.Fprintln(os.Stderr, "Error in decoding JSON into index:", indJsonErr)
				os.Exit(1)
			}
			// declare empty digest variable
			var digest string
			// loop of each index manifest, one entry at a time
			for i := 0; i < len(indexVal.Manifests); i++ {
				// is os linux and arch is amd64 then store entry's digest
				if indexVal.Manifests[i].Platform.Os == "linux" && indexVal.Manifests[i].Platform.Architecture == "amd64" {
					digest = indexVal.Manifests[i].Digest
				}
			}
			// if digest is empty then print <image>: no linux/amd64 manifest found on stderr and exit 1
			if digest == "" {
				fmt.Fprintln(os.Stderr, cfg.Image+":", "no linux/amd64 manifest found")
				os.Exit(1)
			}

			// Build trip 4's URL: `https://` + host + `/v2/` + repository + `/manifests/` + `digest`
			digReqUrl := "https://" + cfg.Host + "/v2/" + cfg.Repository + "/manifests/" + digest
			// Build a GET request with trip 4's URL
			trip4Req, trip4Err := http.NewRequest("GET", digReqUrl, nil)
			if trip4Err != nil {
				fmt.Fprintln(os.Stderr, "URL is malformed due to", trip4Err)
				os.Exit(1)
			}
			// Set `Authorization`: `Bearer` + space + `tokVal.Token`
			trip4Req.Header.Set("Authorization", "Bearer "+tokVal.Token)
			// Set `Accept`: the two manifest formats, comma-separated - OCI manifest and Docker manifest
			trip4Req.Header.Set("Accept", "application/vnd.oci.image.manifest.v1+json, application/vnd.docker.distribution.manifest.v2+json")
			// Send `trip4Req` through the default client; on error, stderr naming registry and error, exit 1
			trip4Resp, trip4RespErr := http.DefaultClient.Do(trip4Req)
			if trip4RespErr != nil {
				fmt.Fprintln(os.Stderr, "Cannot connect to", cfg.Registry, "Error:", trip4RespErr)
				os.Exit(1)
			}
			// No error: `defer` closing `trip4Resp`'s body
			defer trip4Resp.Body.Close()
			// Switch on `trip4Resp`'s status code: `404` not found (stderr, exit 1)
			digStatCode := trip4Resp.StatusCode
			switch digStatCode {
			case 404:
				fmt.Fprintln(os.Stderr, cfg.Name+":"+cfg.Tag+": not found")
				os.Exit(1)
			case 401:
				// check if status is 401 or Status Unauthorized then doesnt exist or is private stderr and exit 1
				fmt.Fprintln(os.Stderr, cfg.Repository, "doesn't exist or is a private repository")
				os.Exit(1)
			// any other status other than 200 then a message with status code and stderr and exit 1
			case 200:
				// Success: Carry on to digest
			default:
				fmt.Fprintln(os.Stderr, "Error due to", digStatCode)
				os.Exit(1)
			}
			// Print trip 4's status (`200`) and `docker-content-digest` from `trip4Resp`
			fmt.Println("Status Code:", digStatCode)
			fmt.Println("Digest:", trip4Resp.Header.Get("docker-content-digest"))
			// else print the picked digest as check line
			fmt.Println("Digest:", digest)
			// assign `trip4Resp` to the shared response variable
			httpResponse = trip4Resp

		// manifest type prints a manifest check line
		case "application/vnd.oci.image.manifest.v1+json", "application/vnd.docker.distribution.manifest.v2+json":
			fmt.Println("This is manifest line")
			// assign `trip3Resp` to the shared response variable
			httpResponse = trip3Resp

		// default image-name: unsupported manifest type <the-type> stderr and exit 1
		default:
			fmt.Fprintln(os.Stderr, cfg.Image+":", "unsupported manifest type", contentVal)
			os.Exit(1)
		}
		// read the shared response's body stream into bytes; on failure, stderr and exit 1
		shareBod, shareErr := io.ReadAll(httpResponse.Body)
		if shareErr != nil {
			fmt.Fprintln(os.Stderr, "Error in reading response:", shareErr)
			os.Exit(1)
		}
		// Declare a manifest struct variable and decode the body bytes into it; on failure, stderr and exit 1
		var manifest Manifest
		manifestErr := json.Unmarshal(shareBod, &manifest)
		if manifestErr != nil {
			fmt.Fprintln(os.Stderr, "Error in decoding the body bytes:", manifestErr)
			os.Exit(1)
		}
		// Print `Config`'s digest from the decoded manifest struct | Decoded `Config`
		fmt.Println("Config's Digest:", manifest.Config.Digest)
		// Loop over the decoded manifest's `Layers` slice, one `Entry` at a time
		for _, layerVal := range manifest.Layers {
			//  Inside the loop: print each layer's `Digest` and `Size` | Layer `Entry` (`Digest`, `Size`)
			fmt.Println("Layer's Digest:", layerVal.Digest)
			fmt.Println("Layer's Size", layerVal.Size)
		}
		// read docker-content-digest with Header.Get and print it
		fmt.Println("Docker-Content-Digest:", trip3Resp.Header.Get("docker-content-digest"))
	// case --help
	case "--help":
		// to use usage as stdout and act as help and exit 0
		usage(os.Stdout)
		os.Exit(0)

	// case default
	// to define all other case and print the unkown word and usage and stderr and exit 1
	default:
		fmt.Fprintln(os.Stderr, "Invalid command used:", os.Args[1])
		usage(os.Stderr)
		os.Exit(1)
	}

}
