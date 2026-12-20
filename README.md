# ★ gh-star-lists

> **Clone and import public GitHub Star Lists into your own account in one command.**

[![GitHub Release](https://shields.io)](https://github.com)
[![Go Version](https://shields.io)](https://go.dev)
[![License: MIT](https://shields.io)](LICENSE)

---

### 💡 Why I Built This
While exploring GitHub for great open-source resources, I came across developers who had spent hours curating amazing, well-organized **Star Lists** (AI tools, CLI utilities, SaaS boilerplates, etc.). 

I wanted to save those curated lists to my own profile—only to realize **GitHub has no built-in way to clone or import someone else's Star Lists**. Clicking into dozens of repositories one by one, starring them, and manually recreating every folder was tedious. So I built **`gh-star-lists`** to turn a 20-minute manual chore into a single terminal command.

---

### ✨ Features
*   **🔗 Direct URL Paste:** Copy any Star List link from your browser and import that exact list immediately.
*   **🎛️ Interactive Visual Selector:** Browse a user's public Star Lists right in your terminal with arrow keys, toggle individual lists, or hit **`★ Select All`**.
*   **👀 Read-Only Preview (`view`):** Inspect anyone's public Star Lists, repo counts, and descriptions without leaving your terminal.
*   **🛡️ Smart Deduplication:** Automatically detects if you already have a list with the same name and merges new repositories cleanly without creating duplicates.
*   **🧪 Safe Dry-Run Mode (`--dry-run`):** Preview every list and repository that will be imported before touching your GitHub account.
*   **🏷️ Custom Prefixes (`--prefix`):** Keep imported lists organized (e.g., `--prefix "ai-"`).

---

### 📦 Installation

#### Prerequisites
1. [GitHub CLI (`gh`)](https://github.com) installed.
2. Ensure your CLI token has the `user` scope (required by GitHub to manage Star Lists):
   ```bash
   gh auth refresh -s user
   ```

#### Install Extension (Windows, macOS, & Linux)
```bash
gh extension install sidsgarage/gh-star-lists
```

---

### 🚀 Usage

#### 1. Interactive Mode (Browse & Select Lists)
Pass any GitHub username to open an interactive checklist with **`★ Select All`** and individual lists:
```bash
gh star-lists import <username>
```
```text
? Select Star Lists from @<username> to import:
  [•] ★ Select All (3 lists, 42 repos)
   AI & Machine Learning (18 repos)
   CLI Utilities (16 repos)
   Developer Tools (8 repos)
```


#### 2. Paste a Direct Star List URL
Copy a Star List link straight from your browser to import just that specific list:
```bash
gh star-lists import https://github.com<username>/lists/<list-slug>
```

#### 3. Import Everything Immediately (`--all`)
Skip the menu and clone every public Star List from a user:
```bash
gh star-lists import <username> --all
```

#### 4. Preview Before Importing (`--dry-run`)
See what would be starred and categorized without modifying your account:
```bash
gh star-lists import <username> --all --dry-run
```

#### 5. Inspect Someone's Lists (`view`)
Quickly list a user's public Star Lists and repository counts:
```bash
gh star-lists view <username>
```

#### 6. Avoid Name Collisions (`--prefix`)
```bash
gh star-lists import <username> --all --prefix "curated-"
```

---

### 🛠️ Flags Reference

| Flag | Short | Description |
| :--- | :---: | :--- |
| `--all` | `-a` | Import all public Star Lists from the target user |
| `--dry-run` | | Preview changes without starring repos or creating lists |
| `--prefix <text>` | | Prepend custom text to imported list names |
| `--help` | `-h` | Show help for any command |

---

### 🤝 Contributing
Contributions, bug reports, and feature ideas are welcome! Feel free to open an issue or submit a Pull Request.

### 📄 License
MIT © [sidsgarage](https://github.com)
