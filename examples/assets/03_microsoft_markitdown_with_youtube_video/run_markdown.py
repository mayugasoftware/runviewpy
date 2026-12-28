from src.markitdown import MarkItDown

def main():
    md = MarkItDown()
    result = md.convert("https://www.youtube.com/watch?v=dQw4w9WgXcQ")

    with open("output.md", "w", encoding="utf-8") as f:
        f.write(result.markdown)

if __name__ == "__main__":
    main()