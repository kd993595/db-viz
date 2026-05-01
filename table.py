import sqlite3
import csv

# Connect to database
conn = sqlite3.connect('./demo.db')
cursor = conn.cursor()

# Create table (you must define columns manually here)
cursor.execute('''
    CREATE TABLE IF NOT EXISTS company_sales (
        company TEXT,
        sales REAL,
        year INTEGER,
        PRIMARY KEY (company, year)
    )
''')

cursor.execute('''
    CREATE TABLE IF NOT EXISTS sales_info (
        saleid INTEGER PRIMARY KEY,
        company TEXT,
        sector TEXT,
        year INTEGER,
        FOREIGN KEY (company, year) REFERENCES company_sales(company, year)
    )
''')

# Open CSV and insert rows
with open('./companysales.csv', 'r') as f:
    reader = csv.reader(f)
    next(reader)  # Skip the header row
    cursor.executemany('INSERT INTO company_sales VALUES (?, ?, ?)', reader)

with open('./sectors.csv', 'r') as f:
    reader = csv.reader(f)
    next(reader)  # Skip the header row
    cursor.executemany('INSERT INTO sales_info (company, sector, year) VALUES (?, ?, ?)', reader)

conn.commit()
conn.close()
