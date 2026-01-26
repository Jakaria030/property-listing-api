# 🏠 Property Listing API

A RESTful API built with Go (Golang) and Beego v2 to fetch and manage property listing data efficiently. The API supports concurrent property fetching, ordered responses, and middleware-based authentication.



## 🚀 Features

- Fetch property details by location (colon seperated, like: usa, usa:florida)
- Concurrent API calls for faster response time
- Preserves input order in responses
- Middleware-based authentication (token verification)
- Structured JSON responses
- Built with Beego v2 framework



## 🛠 Tech Stack

- **Language**: Go (Golang)
- **Framework**: Beego v2
- **Architecture**: MVC
- **Concurrency**: Goroutines & WaitGroup
- **Authentication**: Middleware (Header-based token)


## 📂 Project Structure
```bash
property-listing-api  
│──── conf  
│       └── app.conf  
├──── controllers/  
│       └── error_controller.go  
│       └── property_controller.go  
├──── middlewares/  
│       └── verify_token.go  
├──── models/  
│       └── api_response_model.go  
│       └── property_model.go  
├──── routers/  
│       └── error_route.go  
│       └── property_route.go  
├──── services/  
│       └── location_service.go  
│       └── property_service.go  
├──── utils/  
│       └── api_error.go  
│       └── api_response.go  
│       └── format_data.go  
├──── .gitignore  
├──── main.go  
└──── README.md  
```


### **1. Get Properties By Location**

- **Endpoint**: **`/api/v1/properties/:location?items=true`**
- **Method:** `GET`
- **Headers:** `x-api-key:<your api key>`
- **Sample Response**:
    
```json
{
"success": true,
"message": "Data fetched successfully",
"statusCode": 200,
"Items": [
    {
        "ID": "HA-321703073",
        "Feed": 12,
        "Published": true,
        "GeoInfo": {
            "Categories": [
                {
                    "Name": "USA",
                    "Slug": "usa",
                    "Type": "country",
                    "Display": [
                        "usa"
                    ]
                },
                {
                    "Name": "Florida",
                    "Slug": "usa/florida",
                    "Type": "state",
                    "Display": [
                        "usa",
                        "florida"
                    ]
                },
                {
                    "Name": "Leesburg",
                    "Slug": "usa/florida/leesburg",
                    "Type": "city",
                    "Display": [
                        "usa",
                        "florida",
                        "leesburg"
                    ]
                },
                {
                    "Name": "Mount Dora",
                    "Slug": "usa/florida/mount-dora",
                    "Type": "city",
                    "Display": [
                        "usa",
                        "florida",
                        "mount-dora"
                    ]
                }
            ],
            "City": "Mt Dora",
            "Country": "USA",
            "CountryCode": "US",
            "Display": "Mt Dora, Florida, United States",
            "LocationID": "8982",
            "Lat": "-81.633658",
            "Lng": "28.800514",
            "Slug": "usa/florida/mount-dora"
        },
        "Property": {
            "Amenities": {
                "1": "Air Conditioner",
                "10": "Accessibility",
                "11": "Security/Safety",
                "12": "Sports/Activities",
                "13": "Wellness Facilities",
                "14": "Fireplace/Heating",
                "15": "Entertainment",
                "16": "Barbecue/Outdoor Cooking",
                "2": "Balcony/Terrace",
                "3": "Bedding/Linens",
                "4": "Child Friendly",
                "5": "Internet",
                "6": "Kitchen",
                "7": "Parking",
                "8": "Pet Friendly",
                "9": "TV"
            },
            "Counts": {
                "Bedroom": 1,
                "Bathroom": 1,
                "Occupancy": 2
            },
            "FeatureImage": "quaint-private-cottage-i-us-mt-dora-ha-321703073-0.jpg",
            "IsPetFriendly": true,
            "MinStay": 1,
            "PropertyName": "Quaint Private Cottage in Residential Mount Dora - 1/2 mile from downtown",
            "PropertySlug": "quaint-private-cottage-in-residential-mount-dora-1-2-mile-from-downtown",
            "PropertyType": "Cottage",
            "RoomSize": 500
        },
        "Partner": {
            "ID": "703073",
            "OwnerID": "33489296",
            "Archived": [
                "VRBO"
            ],
            "PropertyType": "Cottage",
            "URL": "https://www.vrbo.com/search?selected=33489296&regionId=8982"
        }
    },
    ...
    ]
}
```



### **2. Some Error Responses**

```json
{
    "success": false,
    "statusCode": 401,
    "message": "Unauthorized: invalid API key"
}
```

```json
{
    "success": false,
    "message": "Location parameter is required",
    "statusCode": 400
}
```

```json
{
    "success": false,
    "message": "Items query parameter is required and must be true",
    "statusCode": 400
}
```

```json
{
    "success": false,
    "message": "Invalid API configuration",
    "statusCode": 500
}
```

```json
{
    "success": false,
    "message": "Failed to fetch data from API",
    "statusCode": 502
}
```

## Getting Started
Follow these steps to set up and run the project locally:

1. Clone the repository:
   ```bash
   git clone https://github.com/Jakaria030/property-listing-api.git
   ```
2. Navigate to the project directory:
   ```bash
   cd property-listing-api
   ```
3. Create conf folder in root dir and inside this folder create app.conf file:
   ```bash
   appname=property-listing-api
   httpport=8080
   runmode=dev
   api=http://192.168.0.35:8099/api
   x-api-key=<your api key>
   ```
4. Run the development server:
   ```bash
   bee run
   ```

## Additional Resources
- [Go Documentation](https://go.dev/doc/)
- [Beego Documentation](https://mehedimk.github.io/Beego/docs/install/bee.html)