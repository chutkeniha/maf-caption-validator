# **README.md — MAF Caption Validator**

## Overview  
The **MAF Caption Validator** is a command‑line tool that validates caption files (`.srt` or `.vtt`) based on:

- **Coverage**: Ensures captions cover a required percentage of a given time window  
- **Language**: Sends caption text to a language‑detection endpoint and verifies the result is `"en-US"`  
- **JSON Output**: Prints validation failures as JSON objects  
- **Docker Support**: Fully runnable inside a Docker container  

If all validations pass, the program produces **no output**, as required.

---

## Features  
- Parse `.srt` and `.vtt` caption formats  
- Calculate caption coverage between `t_start` and `t_end`  
- Validate coverage against a required percentage  
- Send caption text to a language detection endpoint  
- Validate that the detected language is `"en-US"`  
- Print failures as structured JSON  
- Fully containerized with Docker  

---

## Running Locally (Go)

### **Prerequisites**
- Go **1.26.2+**
- A running language endpoint (mock server or real API)

### **Run the validator**
