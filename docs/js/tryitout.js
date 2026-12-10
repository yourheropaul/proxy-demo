function generateElements(html) {
  const template = document.createElement("template");
  template.innerHTML = html.trim();
  return template.content.children;
}

document
  .querySelectorAll("th.filename > span.filename, .highlight > span.filename")
  .forEach((el) => {
    const source = el.innerHTML;

    if (!source.match(/proxy.yaml$/) || source == "proxy.yaml") {
      return;
    }

    el.parentNode.classList.add("tryitout");

    const link = generateElements("<a href=''>Try it out</a>")[0];
    link.addEventListener("click", async (e) => {
      e.preventDefault();
      const response = await fetch("/tryitout/api/create-proxy", {
        method: "POST",
        body: JSON.stringify({ source }),
      });
      const data = await response.json();
      window.open(data.url, "_blank");
    });

    el.after(link);
  });
