package main

import (
	"database/sql"
	"fmt"
	"log/slog"

	"github.com/kd993595/db-viz/plot"
	_ "github.com/ncruces/go-sqlite3/driver"
)

func printCompRows(db *sql.DB) {
	rows, err := db.Query("Select company, sales, year from company_sales;")
	if err != nil {
		panic(err)
	}
	defer rows.Close()

	comps := make([]string, 0)
	sales := make([]float64, 0)
	years := make([]int, 0)
	for rows.Next() {
		var company string
		var sale float64
		var year int

		err := rows.Scan(&company, &sale, &year)
		if err != nil {
			panic(err)
		}
		comps = append(comps, company)
		sales = append(sales, sale)
		years = append(years, year)
	}
	if err = rows.Err(); err != nil {
		panic(err)
	}

	for i := range comps {
		fmt.Printf("Year: %d, Company: %s, Sales: %.2f\n", years[i], comps[i], sales[i])
	}
}

func printAggRows(db *sql.DB) {
	rows, err := db.Query("Select company, count(case when sector='Health Care' then 1 end) as health_count, count(case when sector='Technology' then 1 end) as tech_count, count(case when sector='Finance' then 1 end) as finance_count, year from sales_info where company='Lozark' group by year ;")
	if err != nil {
		panic(err)
	}
	defer rows.Close()

	cols, _ := rows.ColumnTypes()
	// for i := range cols {
	// 	rtype := cols[i].ScanType()
	// 	fmt.Printf("type: %T,rtypename: %s, database typename: %s, name: %s\n", cols[i].ScanType(), rtype.Name(), cols[i].DatabaseTypeName(), cols[i].Name())
	// }

	for rows.Next() {
		values := make([]any, len(cols))
		scanArgs := make([]any, len(cols))
		for i := range values {
			scanArgs[i] = &values[i]
		}
		for i := range values {
			values[i] = new(any)
		}
		err := rows.Scan(scanArgs...)
		if err != nil {
			panic(err)
		}
		fmt.Printf("company: %s, year: %d, health: %d, tech: %d, service: %d\n", values[0].(string), values[4].(int64), values[1].(int64), values[2].(int64), values[3].(int64))
		// for i := range values {
		// 	fmt.Printf("(%d) type: %T, value: %v | ", i, values[i], values[i])
		// }
		// fmt.Println("")
	}
}

func main() {
	db, _ := sql.Open("sqlite3", "file:demo.db")
	defer db.Close()

	// printCompRows(db)
	// printAggRows(db)
	aes := plot.Aesthetic{X: "year.company_sales", Y: "sales.company_sales", Filter: plot.NewFilter().IN("company", []string{"Evercorp"})}
	dplot := plot.NewPlot(db, slog.Default())
	dplot.Aes(aes)
	dplot.AddGeometry(&plot.GeomPoint{})
	dplot.AddGeometry(plot.NewGeomPiePoint("sector", plot.Count("sector"),
		plot.Relation("sales_info").Where(plot.NewFilter().EQ("year", plot.ParentX()).EQ("company", plot.Parent("company"))).GroupBy("sector")))
	svg, err := dplot.Render(500, 500)
	if err != nil {
		panic(err)
	}
	fmt.Println(svg)
	// dplot.ScalarXAxis()

}
