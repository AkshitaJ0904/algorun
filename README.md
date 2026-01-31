
**"Live: https://algorun.onrender.com"**

<img width="1227" height="827" alt="Screenshot 2026-01-31 at 7 54 56 PM" src="https://github.com/user-attachments/assets/81140180-5dcf-4f6b-bff1-f5c4b69ef495" />


# ⭐ **ALGORUN — A Modern, Interactive, Multi-Language Code Runner & Problem Judge**
<img width="1113" height="830" alt="Screenshot 2026-01-31 at 7 55 47 PM" src="https://github.com/user-attachments/assets/334d048b-cab9-4021-abe0-3d9fcc43d1f9" />

<img width="1357" height="826" alt="Screenshot 2026-01-31 at 7 52 17 PM" src="https://github.com/user-attachments/assets/6eae8660-c643-43a2-9ede-aeb5a2cf7679" />

<img width="1459" height="838" alt="Screenshot 2026-01-31 at 7 51 34 PM" src="https://github.com/user-attachments/assets/b3be2d85-67fe-4aa6-8375-9811d7d971cb" />


> **“I wanted to blend the trend of developer tools, interactive learning, and problem-solving into one experience—so I built AlgoRun.”**

AlgoRun is a fully-containerized, multi-language code execution engine with a clean UI and plug-and-play problem system.
It’s designed not as a competitor to classical coding platforms but as a **creative fusion of learning, engineering, and developer UX**.

I built AlgoRun because I love creating tools that **feel modern**, **respond instantly**, and allow users (and myself!) to explore logic in a fun, controlled sandbox.

---

# 🎯 **Why I Created AlgoRun**

Not out of frustration.
Not to replace existing platforms.
But to **experiment with something futuristic**:

* interactive, instant code execution
* problem-solving that feels like “mini self-hosted LeetCode”
* DevTools-inspired interface
* simple JSON-driven problem definitions
* container-based multi-language execution
* local-first, extensible, customizable

AlgoRun is my attempt at blending:

🧠 **CS Fundamentals**
🎨 **UI/UX intuition**
🚀 **Systems thinking**
🐳 **Container sandboxing**
📚 **Problem-solving culture**

…into one compact, personal project.

---

# ✨ **What Makes AlgoRun Unique**

### 🖥 1. Beautiful, minimal, developer-first UI

Mirrors the feel of modern coding platforms.

### 🔥 2. Multi-language sandbox (C, C++, Java, Python, Go)

Automated judging in isolated Docker containers.

### 📦 3. Problem files = pure JSON

Add problems without rebuilding anything.

### ⚙️ 4. Fully local

Runs on your laptop, your server, your Render cloud deployment.

### 📡 5. API-first architecture

You can call AlgoRun programmatically via `/submit`.

### 🚀 6. Deployment-ready

Render, Docker Compose, VPS — everything supported.

---

# 🛠 **Tech Stack**

### **Backend (Judge Engine)**

* Go
* Custom sandbox runner
* Multi-language compiler/invoker
* Concurrency-based execution engine

### **Frontend**

* HTML / TailwindCSS
* Lightweight static UI
* Problem viewer + code editor

### **Infrastructure**

* Multi-stage Dockerfile
* Docker Compose local deployment
* Render (production deployment)

### **Execution Support Languages**

* C
* C++
* Java
* Python
* Go

---

# 🧩 **How AlgoRun Works (Architecture Overview)**

![Image](https://miro.medium.com/1%2Am3jEkdc9SKTK6vNPhRHCqg.jpeg)

![Image](https://images.openai.com/static-rsc-3/0q1Ikw4kGGd_Ib3WtHedVwUSoMfIXBCmdiYqfORkG8eMs4vlt1oWGze_VuqRmzfrILb24YHQ0SYD2KsnbJ6aCwNLi4tAQ-AjJbn40GpuZIA?purpose=fullsize)

1. User writes code in the UI
2. UI sends a POST request → `/submit`
3. AlgoRun creates a **language-specific temp container**
4. Code is compiled/executed inside the sandbox
5. Output is validated against the problem’s expected results
6. Response sent back → displayed instantly

---

# 📁 **Recommended Screenshots to Add to Your GitHub README**

### 📸 **1. Home / Problem List Page**

Place after “Features” section
**Screenshot should show:**

* list of problems
* clean UI
* consistency

### 📸 **2. Problem Viewer Page**

Place after “Add Problems Easily”
**Screenshot should show:**

* title
* description
* constraints
* test cases

### 📸 **3. Code Editor + Submit Button**

Place under “How AlgoRun Works”
**Screenshot shows:**

* editor area
* run/submit buttons
* language selector

### 📸 **4. Judge Output Panel**

Place under “Features: Instant Feedback”
**Screenshot shows:**

* input
* output
* expected output
* success / failure color coding

### 📸 **5. Folder Structure Overview**

Optional but adds professionalism.

---

# 📦 **Installation & Running Locally**

```bash
git clone https://github.com/Akshitaj0904/algorun
cd algorun
docker-compose up --build
```

Visit:

```
http://localhost:8080
```

---

# 🚀 **Deploying on Render**

* Push repo to GitHub
* Create a Web Service
* Runtime: Docker
* Add environment variables:

```
PORT = 8080
PROBLEMS_DIR = /app/problems
```

Render builds automatically.

---

# ➕ **Adding New Problems**

Drop a `.json` file in `/problems`:

```json
{
  "id": "reverse-string",
  "title": "Reverse String",
  "description": "Reverse a given string.",
  "tests": [
    {"input": "hello", "output": "olleh"}
  ]
}
```

AlgoRun picks it up instantly — no rebuild needed.

---

# 🌟 **Future Roadmap**

* Dark mode
* Online execution logs
* User accounts & submissions history
* Problem difficulty & tagging
* VSCode-like UI polish
* AI hints & solution breakdowns

---

# ❤️ **If you enjoy this project**

Give it a ⭐ on GitHub — it encourages me to keep building cool, creative things.

