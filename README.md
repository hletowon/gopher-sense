Gopher-Sense 🧠
An AI-Powered CLI Toolkit for Developers

Description
Gopher-Sense is a lightweight command-line tool built in Go that integrates with the Gemini Pro API. It allows developers to get instant insights, code explanations, or sentiment analysis without leaving the terminal. This project serves as a capstone for the Moringa School "AI for Software Developers" course.

Key Features
Instant AI Analysis: Direct communication with Gemini 1.5 Flash/Pro.

Secure by Design: No hardcoded API keys; uses environment variables.

Compiled Speed: Built with Go for near-instant execution on Windows.

Installation
Clone the Repo: git clone https://github.com/hletowon/gopher-sense.git

Set API Key: - Windows (CMD): set GEMINI_API_KEY=your_key

Windows (PS): $Env:GEMINI_API_KEY="your_key"

Build: go build -o gopher.exe main.go

Usage
.\gopher.exe "Your question or text here"
