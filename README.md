# DeutschAI — German GenAI Learning Platform

An independent German-language adaptation of the [ExamPro/freeCodeCamp Generative AI Bootcamp](https://www.youtube.com/watch?v=DOXJ7s1D6iE). DeutschAI is designed for CEFR levels A1, A2, B1, and B2.

## Project vision
Build a language portal where students practice curated German vocabulary in study sessions and teachers manage word groups. The first study activity is an AI-powered English-to-German sentence constructor that adapts vocabulary and grammar hints to the learner’s level.

## Pre-week deliverables
- [Architecture and requirements](docs/architecture.md)
- [Model and deployment decisions](docs/model-selection.md)
- [Sentence constructor prompt and conversation state](prompts/sentence-constructor.md)
- [German vocabulary dataset](data/a1-b2-vocabulary.csv) with 800 entries, 200 each for A1, A2, B1, and B2
- [Prompt iteration and evaluation plan](evals/sentence-constructor.md)

## Weekly Report
- [Pre-Week Report](weekly-reports/pre-week.md)

## Planned activities
Sentence constructor, writing practice, text adventure immersion game, light visual novel immersion reading, visual vocabulary flashcards, and speaking practice.

## Status
Pre-week design, vocabulary, and prompt prototyping are complete. The Pre-Week Report summarizes the live ChatGPT test and remaining evaluation work. The backend, UI, model deployment, and RAG pipeline are planned.

## Next milestone
Week 1: implement the language portal backend, vocabulary storage and study sessions. Technology choices are provisional.
