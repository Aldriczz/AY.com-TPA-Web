FROM python:3.9-slim

WORKDIR /app

COPY requirements.txt .

RUN pip install --no-cache-dir -r requirements.txt

RUN python -c "import nltk; nltk.download('stopwords'); nltk.download('punkt'); nltk.download('wordnet'); nltk.download('averaged_perceptron_tagger')"

COPY spam_detection_flask.py .
COPY multinomial_nb_model.pkl .

EXPOSE 8000

CMD ["python", "spam_detection_flask.py"]