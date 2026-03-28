

Project Structure:
    -> Controllers (Request Handlers)
        - user_controllers.go
        - farmers_controllers.go
    
    -> dtos (Data Transfer Object)
        - global_dtos.go
        - users_dtos.go
    
    -> initializers (Setup Functions)
        - database.go
        - loadEnvironmentVariables.go

    -> Middleware (auth gateways, gateways for others etc)
        - cors.go
        - require_auth.go

    -> migrate
        - migrate.go

    -> models 
        - user_model.go
        - farmer_model.go
        - suppliers_model.go

    -> go.mod
    -> go.sum
    -> cmd
        - main.go