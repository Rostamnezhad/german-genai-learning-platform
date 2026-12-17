## bussiness goal:
keep in mind about the project : 
a language learning school wants to build a prototype of learning portal which will act as three things:
1. inventory of possible vocabulary that can be learned 
2. act as a learning record store ( LRS ), providing correct and wrong score on practice vocab 
3. a unified launched to launch different apps 

## technical requirements: 
    -The backend will be built using Go
    -The database will be SQLite 
    -The API always return json

## Database Schema
    -we have the following tables: 
    - words - stored vocabulary words
        - id integer
        - german string
        - english string
        - parts json
    -words_groups join table for words and groups many-to-many
    -groups - thematic groups of words 
    - study-sessions - records of study sessions grouping word-review-items
    -study activities - a specific study activity, linking a study session to a group
    - word-review-items - a record of word practice, determining if the word was correct or not

 ## API Endpoints 