# Custom Prescore Plugin for Kubernetes Scheduler

## Description

The custom-prescore-plugin is a Go-based plugin designed to extend the Kubernetes scheduler framework by providing custom prescore functionality. This plugin allows users to implement custom logic that influences the scheduling of pods before the final scoring phase, enhancing the flexibility and efficiency of pod scheduling in a Kubernetes cluster.

## Features

- Custom prescore logic implementation
- It containes the integration with Kubernetes scheduler
- Enhanced scheduling decisions based on custom criteria or Custom algorithms

## Prerequisites

- Go programming language (version 1.22.2 or higher)

## Installation

1. **Clone the Repository**

   ```sh
   git clone https://gitlab.com/idmg/glc/glc-repo.git
   ```
   - Go to the directory the project is cloned.
   - For example : 
   ```sh
   cd d:/Projects/glc-repo
   ```
   - After selecting the git repository directory go inside the project by running
   ```sh
   cd T32\src\modules\plugins\k8s_prescore_logging_plugin\custom-prescore-plugin
   ```
2. **Download the Dependencies**
    - Run the following commands one by one
    - The first command is downloading the all kubernetes dependencies for the custom prescore  plugin
    ```sh
     download-deps.sh v1.27.7
    ```  
    - The below command will download all the go dependencies required for the project. 
   ```sh
     go mod download
   ```
   - Tidy makes sure go. mod matches the source code in the module. It adds any missing modules necessary to build the current module's packages and dependencies, and it removes unused modules that don't provide any relevant packages
   ```sh  
     go mod tidy
   ```  

3. **Build the Project locally**
    - Run below command to build the custom prescore plugin
    ```sh
    make local  
     ```
   you will see the following output and after building the project.
   ![alt text](image.png)
4. **Run the custom prescore plugin locally**
   - To Run the custom prescore plugin run the below command
   ```sh
      go run main.go
   ``` 
   You will get the output of the plugin here 
   ![alt text](image-1.png)

   - from the above output we can see that the plugin should be accessiable at the port of 8081 by default.
5. **Testing the plugin swagger documentation**
   - Open the browser and type
   ```sh
      http://localhost:8081/swagger/index.html
   ``` 
   - You will see the following swagger ui
   ![alt text](image-2.png)

   In the next phase of the documentation will guide step by step how to run plugin as docker container. 
## Docker Installation 
- to be continue


## Cluster Installation 
- to be continue