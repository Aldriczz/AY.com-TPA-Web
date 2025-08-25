
const SEARCH_HISTORY_KEY = "aycom_search_history";
const MAX_HISTORY_ITEMS = 10;

export function getSearchHistory(): string[] {
  try {
    const storedHistory = localStorage.getItem(SEARCH_HISTORY_KEY);
    if (storedHistory) {
      return JSON.parse(storedHistory);
    }
  } catch (error) {
    console.error("Error retrieving search history:", error);
  }
  return [];
}

export function addToSearchHistory(term: string): void {
  if (!term.trim()) return;

  try {
    const history = getSearchHistory();

    const filteredHistory = history.filter(item => item.toLowerCase() !== term.toLowerCase());

    const newHistory = [term, ...filteredHistory].slice(0, MAX_HISTORY_ITEMS);

    localStorage.setItem(SEARCH_HISTORY_KEY, JSON.stringify(newHistory));
  } catch (error) {
    console.error("Error adding to search history:", error);
  }
}

export function clearSearchHistory(): void {
  try {
    localStorage.removeItem(SEARCH_HISTORY_KEY);
  } catch (error) {
    console.error("Error clearing search history:", error);
  }
}

export function removeFromSearchHistory(term: string): void {
  try {
    const history = getSearchHistory();
    const newHistory = history.filter(item => item !== term);
    localStorage.setItem(SEARCH_HISTORY_KEY, JSON.stringify(newHistory));
  } catch (error) {
    console.error("Error removing from search history:", error);
  }
}
