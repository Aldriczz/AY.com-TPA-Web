from flask import Flask, request, jsonify
import pickle
import nltk
from nltk.tag import pos_tag
from nltk.tokenize import word_tokenize
from nltk.corpus import stopwords
from nltk.stem import SnowballStemmer
from nltk.stem import WordNetLemmatizer
import string

nltk.download('stopwords', quiet=True)
nltk.download('punkt', quiet=True)
nltk.download('wordnet', quiet=True)
nltk.download('averaged_perceptron_tagger', quiet=True)

app = Flask(__name__)

stemmer = SnowballStemmer('english')
lemmatizer = WordNetLemmatizer()

def get_tag(tag):
    if tag == "jj":
        return 'a'
    elif tag in ['vb', 'nn', 'rb']:
        return tag[0]
    else:
        return None

def lemmatizing(word_list):
    lemmatized = []
    tagged = pos_tag(word_list)
    for word, tag in tagged:
        label = get_tag(tag.lower())
        if label:
            lemmatized.append(lemmatizer.lemmatize(word, label))
        else:
            lemmatized.append(word)
    return lemmatized

def preprocess(sentence):
    stop_words = stopwords.words('english')
    punctuation = string.punctuation
    punctuation += '…'
    punctuation += "n't"

    word_list = word_tokenize(sentence)
    word_list = [word.lower() for word in word_list]
    removed_punctuation = [word for word in word_list if word not in punctuation]
    removed_stopwords = [word for word in removed_punctuation if word not in stop_words]

    stemmed = [stemmer.stem(word) for word in removed_stopwords]
    lemmatized = lemmatizing(stemmed)
    return ' '.join(lemmatized)

try:
    with open('/app/multinomial_nb_model.pkl', 'rb') as model_file:
        model, vectorizer = pickle.load(model_file)
except FileNotFoundError:
    print("Model file not found.")
    model = None
    vectorizer = None

@app.route("/predict", methods=["POST"])
def predict_spam():
    if model is None or vectorizer is None:
        return jsonify({"error": "Model not loaded."}), 500
    
    data = request.get_json()
    if not data or "message" not in data:
        return jsonify({"error": "No message provided"}), 400
    
    message = data["message"]
    processed_message = preprocess(message)
    
    message_vector = vectorizer.transform([processed_message])
    
    prediction = model.predict(message_vector)[0]
    
    probabilities = model.predict_proba(message_vector)[0]
    spam_probability = probabilities[1] if prediction == "spam" else probabilities[0]
    
    return jsonify({
        "prediction": prediction,
        "probability": float(spam_probability),
        "message": "This message is classified as spam." if prediction == "spam" else "This message is classified as ham (not spam)."
    })

@app.route("/", methods=["GET"])
def health_check():
    return jsonify({"status": "healthy"})

if __name__ == "__main__":
    app.run(host="0.0.0.0", port=8000, debug=True)