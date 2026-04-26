# Resume Parser API Architecture Diagram

This diagram illustrates the high-level architecture of the Resume Parser API, a Go-based REST service for extracting structured data from PDF resumes using AI.

```mermaid
graph TD
    A[Client<br/>e.g., Postman, Web App] -->|HTTP POST /api/v1/parse-resume<br/>Multipart PDF Upload| B[Router<br/>Gin Framework]
    A -->|HTTP GET /api/v1/health| B

    B --> C[Controller Layer<br/>HealthController / ResumeController]
    C --> D[Service Layer<br/>HealthService / ResumeService]

    D --> E[Parser Layer<br/>PDFParser<br/>Extracts text from PDF]
    D --> F[Integration Layer<br/>OpenAI Client<br/>Sends text to GPT-4o-mini]
    D --> G[Utility Layer<br/>File Utils<br/>Saves temp files to ./tmp]

    E --> D
    F --> D
    G --> D

    D --> C
    C --> H[Models Layer<br/>APIResponse<br/>Formats JSON response]
    C --> A

    I[External Dependencies] --> F
    I --> E
    I --> B

    I[OpenAI API<br/>PDF Library<br/>Gin Framework]

    classDef layer fill:#e1f5fe,stroke:#01579b,stroke-width:2px;
    classDef external fill:#fff3e0,stroke:#e65100,stroke-width:2px;

    class B,C,D,E,F,G,H layer;
    class I external;
```

## Key Flow Explanation
1. **Client** sends a request (upload PDF or health check).
2. **Router** directs to the appropriate controller.
3. **Controller** validates input and calls the service.
4. **Service** orchestrates: saves file, extracts text, calls AI, formats response.
5. **Parser** handles PDF text extraction.
6. **OpenAI Client** integrates with AI for structured data extraction.
7. **Utilities** manage file I/O.
8. **Models** ensure consistent API responses.
9. Response flows back to the client.

## Technologies Used
- **Go 1.25.3**: Core language.
- **Gin**: Web framework for routing.
- **ledongthuc/pdf**: PDF text extraction.
- **OpenAI GPT-4o-mini**: AI processing.
- **Environment**: OPENAI_API_KEY required.

## Benefits
- Automates resume parsing for HR/recruiters.
- Reduces manual effort and errors.
- Scalable, stateless design.</content>
<parameter name="filePath">/Users/chandanpradhan/Documents/resume_parser/architecture.md