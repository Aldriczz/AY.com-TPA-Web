FROM python:3.9-slim

WORKDIR /app

COPY requirements.txt .

RUN pip install --no-cache-dir -r requirements.txt

# A shared folder, so that the data is also found when the container does not run as root.
RUN python -m nltk.downloader -d /usr/share/nltk_data stopwords punkt wordnet averaged_perceptron_tagger

COPY spam_detection_flask.py .
COPY multinomial_nb_model.pkl .

EXPOSE 8000

CMD ["python", "spam_detection_flask.py"]