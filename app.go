package main
import("context";"database/sql";"errors";"fmt";"os";"path/filepath";"regexp";"strconv";"strings";"time";_ "modernc.org/sqlite")
type App struct{ctx context.Context;db *sql.DB}
type Lab struct{ID int64 `json:"id"`;Name string `json:"name"`}
type Clinic struct{ID int64 `json:"id"`;Name string `json:"name"`}
type Service struct{ID int64 `json:"id"`;Name string `json:"name"`;LabPrice int64 `json:"labPrice"`}
type PriceRow struct{ServiceID int64 `json:"serviceId"`;Name string `json:"name"`;LabPrice int64 `json:"labPrice"`;ClinicPrice *int64 `json:"clinicPrice"`}
type Template struct{ID int64 `json:"id"`;Name string `json:"name"`;ServiceIDs []int64 `json:"serviceIds"`}
type FormInput struct{LabID int64 `json:"labId"`;ClinicID int64 `json:"clinicId"`;Owner string `json:"owner"`;Animal string `json:"animal"`;Pet string `json:"pet"`;Age string `json:"age"`;Sex string `json:"sex"`;Breed string `json:"breed"`;Services []int64 `json:"services"`}
type FormItem struct{Name string `json:"name"`;LabPrice int64 `json:"labPrice"`;ClinicPrice int64 `json:"clinicPrice"`}
type Form struct{ID int64 `json:"id"`;Date string `json:"date"`;Owner string `json:"owner"`;Animal string `json:"animal"`;Pet string `json:"pet"`;Age string `json:"age"`;Sex string `json:"sex"`;Breed string `json:"breed"`;Lab string `json:"lab"`;Clinic string `json:"clinic"`;LabTotal int64 `json:"labTotal"`;ClinicTotal int64 `json:"clinicTotal"`;CourierPay int64 `json:"courierPay"`;Items []FormItem `json:"items"`}
var moneyRE=regexp.MustCompile("^[0-9]+([.,][0-9]{1,2})?$")
func NewApp()(*App,error){base,e:=os.UserConfigDir();if e!=nil{return nil,e};dir:=filepath.Join(base,"FCPa");if e=os.MkdirAll(dir,0755);e!=nil{return nil,e};db,e:=sql.Open("sqlite",filepath.Join(dir,"fcpa.db"));if e!=nil{return nil,e};db.SetMaxOpenConns(1);db.SetMaxIdleConns(1);for _,pragma:=range []string{"PRAGMA foreign_keys=ON","PRAGMA busy_timeout=5000"}{if _,e=db.Exec(pragma);e!=nil{db.Close();return nil,e}};a:=&App{db:db};if e=a.migrate();e!=nil{db.Close();return nil,e};return a,nil}
func(a *App)startup(ctx context.Context){a.ctx=ctx};func(a *App)Close(){if a.db!=nil{a.db.Close()}}
func(a *App)migrate()error{ss:=[]string{
"CREATE TABLE IF NOT EXISTS labs(id INTEGER PRIMARY KEY,name TEXT NOT NULL UNIQUE)",
"CREATE TABLE IF NOT EXISTS clinics(id INTEGER PRIMARY KEY,name TEXT NOT NULL UNIQUE)",
"CREATE TABLE IF NOT EXISTS services(id INTEGER PRIMARY KEY,lab_id INTEGER NOT NULL REFERENCES labs(id) ON DELETE CASCADE,name TEXT NOT NULL,lab_price INTEGER NOT NULL CHECK(lab_price>=0),UNIQUE(lab_id,name))",
"CREATE TABLE IF NOT EXISTS clinic_prices(clinic_id INTEGER NOT NULL REFERENCES clinics(id) ON DELETE CASCADE,service_id INTEGER NOT NULL REFERENCES services(id) ON DELETE CASCADE,price INTEGER NOT NULL CHECK(price>=0),PRIMARY KEY(clinic_id,service_id))",
"CREATE TABLE IF NOT EXISTS forms(id INTEGER PRIMARY KEY,lab_id INTEGER NOT NULL REFERENCES labs(id),clinic_id INTEGER NOT NULL REFERENCES clinics(id),owner TEXT NOT NULL,animal TEXT NOT NULL,pet TEXT,age TEXT,sex TEXT,breed TEXT,created_at TEXT NOT NULL,lab_total INTEGER NOT NULL,clinic_total INTEGER NOT NULL)",
"CREATE TABLE IF NOT EXISTS form_items(id INTEGER PRIMARY KEY,form_id INTEGER NOT NULL REFERENCES forms(id) ON DELETE CASCADE,name TEXT NOT NULL,lab_price INTEGER NOT NULL,clinic_price INTEGER NOT NULL)",
"CREATE TABLE IF NOT EXISTS templates(id INTEGER PRIMARY KEY,lab_id INTEGER NOT NULL REFERENCES labs(id) ON DELETE CASCADE,name TEXT NOT NULL,UNIQUE(lab_id,name))",
"CREATE TABLE IF NOT EXISTS template_items(template_id INTEGER NOT NULL REFERENCES templates(id) ON DELETE CASCADE,service_id INTEGER NOT NULL REFERENCES services(id) ON DELETE CASCADE,PRIMARY KEY(template_id,service_id))",
"CREATE INDEX IF NOT EXISTS idx_forms_date ON forms(created_at DESC)"};for _,s:=range ss{if _,e:=a.db.Exec(s);e!=nil{return e}};return nil}
func parseMoney(s string)(int64,error){s=strings.TrimSpace(strings.ReplaceAll(s," ",""));if !moneyRE.MatchString(s){return 0,errors.New("Введите цену в формате 1700 или 1700,50")};p:=strings.SplitN(strings.ReplaceAll(s,",","."),".",2);w,_:=strconv.ParseInt(p[0],10,64);var c int64;if len(p)==2{f:=p[1];if len(f)==1{f+="0"};c,_=strconv.ParseInt(f,10,64)};return w*100+c,nil}
func(a *App)ListLabs()([]Lab,error){r,e:=a.db.Query("SELECT id,name FROM labs ORDER BY name");if e!=nil{return nil,e};defer r.Close();o:=[]Lab{};for r.Next(){var x Lab;if e=r.Scan(&x.ID,&x.Name);e!=nil{return nil,e};o=append(o,x)};return o,r.Err()}
func(a *App)CreateLab(n string)error{n=strings.TrimSpace(n);if n==""{return errors.New("Введите название лаборатории")};_,e:=a.db.Exec("INSERT INTO labs(name) VALUES(?)",n);return e}
func(a *App)ListClinics()([]Clinic,error){r,e:=a.db.Query("SELECT id,name FROM clinics ORDER BY name");if e!=nil{return nil,e};defer r.Close();o:=[]Clinic{};for r.Next(){var x Clinic;if e=r.Scan(&x.ID,&x.Name);e!=nil{return nil,e};o=append(o,x)};return o,r.Err()}
func(a *App)CreateClinic(n string)error{n=strings.TrimSpace(n);if n==""{return errors.New("Введите название клиники")};_,e:=a.db.Exec("INSERT INTO clinics(name) VALUES(?)",n);return e}
func(a *App)ListServices(lab int64)([]Service,error){r,e:=a.db.Query("SELECT id,name,lab_price FROM services WHERE lab_id=? ORDER BY name",lab);if e!=nil{return nil,e};defer r.Close();o:=[]Service{};for r.Next(){var x Service;if e=r.Scan(&x.ID,&x.Name,&x.LabPrice);e!=nil{return nil,e};o=append(o,x)};return o,r.Err()}
func(a *App)CreateService(lab int64,n,p string)error{c,e:=parseMoney(p);if e!=nil{return e};n=strings.TrimSpace(n);if n==""{return errors.New("Введите название исследования")};_,e=a.db.Exec("INSERT INTO services(lab_id,name,lab_price) VALUES(?,?,?)",lab,n,c);return e}
func(a *App)ListPrices(clinic,lab int64)([]PriceRow,error){r,e:=a.db.Query("SELECT s.id,s.name,s.lab_price,cp.price FROM services s LEFT JOIN clinic_prices cp ON cp.service_id=s.id AND cp.clinic_id=? WHERE s.lab_id=? ORDER BY s.name",clinic,lab);if e!=nil{return nil,e};defer r.Close();o:=[]PriceRow{};for r.Next(){var x PriceRow;var p sql.NullInt64;if e=r.Scan(&x.ServiceID,&x.Name,&x.LabPrice,&p);e!=nil{return nil,e};if p.Valid{v:=p.Int64;x.ClinicPrice=&v};o=append(o,x)};return o,r.Err()}
func(a *App)SetClinicPrice(clinic,service int64,p string)error{c,e:=parseMoney(p);if e!=nil{return e};_,e=a.db.Exec("INSERT INTO clinic_prices(clinic_id,service_id,price) VALUES(?,?,?) ON CONFLICT(clinic_id,service_id) DO UPDATE SET price=excluded.price",clinic,service,c);return e}
func(a *App)ListTemplates(labID int64)([]Template,error){
	rows,e:=a.db.Query("SELECT id,name FROM templates WHERE lab_id=? ORDER BY name",labID);if e!=nil{return nil,e}
	out:=[]Template{};for rows.Next(){var t Template;if e=rows.Scan(&t.ID,&t.Name);e!=nil{rows.Close();return nil,e};out=append(out,t)};if e=rows.Err();e!=nil{rows.Close();return nil,e};rows.Close()
	for i:=range out{r,err:=a.db.Query("SELECT service_id FROM template_items WHERE template_id=? ORDER BY service_id",out[i].ID);if err!=nil{return nil,err};out[i].ServiceIDs=[]int64{};for r.Next(){var id int64;if err=r.Scan(&id);err!=nil{r.Close();return nil,err};out[i].ServiceIDs=append(out[i].ServiceIDs,id)};if err=r.Err();err!=nil{r.Close();return nil,err};r.Close()};return out,nil
}
func(a *App)CreateTemplate(labID int64,name string,serviceIDs []int64)error{
	name=strings.TrimSpace(name);if name==""{return errors.New("Введите название шаблона")};if len(serviceIDs)==0{return errors.New("Выберите исследования для шаблона")}
	tx,e:=a.db.Begin();if e!=nil{return e};defer tx.Rollback();res,e:=tx.Exec("INSERT INTO templates(lab_id,name) VALUES(?,?)",labID,name);if e!=nil{return e};id,_:=res.LastInsertId();seen:=map[int64]bool{}
	for _,sid:=range serviceIDs{if seen[sid]{continue};seen[sid]=true;var count int;if e=tx.QueryRow("SELECT COUNT(*) FROM services WHERE id=? AND lab_id=?",sid,labID).Scan(&count);e!=nil{return e};if count==0{return errors.New("Исследование не относится к выбранной лаборатории")};if _,e=tx.Exec("INSERT INTO template_items(template_id,service_id) VALUES(?,?)",id,sid);e!=nil{return e}}
	return tx.Commit()
}
func(a *App)DeleteTemplate(id int64)error{_,e:=a.db.Exec("DELETE FROM templates WHERE id=?",id);return e}
func(a *App)CreateForm(in FormInput)(Form,error){in.Owner=strings.TrimSpace(in.Owner);if in.Owner==""{return Form{},errors.New("Введите ФИО владельца")};if len(in.Services)==0{return Form{},errors.New("Выберите хотя бы одно исследование")};if in.Animal!="Кошка"&&in.Animal!="Собака"&&in.Animal!="Другое"{return Form{},errors.New("Выберите вид животного")}
tx,e:=a.db.Begin();if e!=nil{return Form{},e};defer tx.Rollback();var lab,clinic string;if e=tx.QueryRow("SELECT name FROM labs WHERE id=?",in.LabID).Scan(&lab);e!=nil{return Form{},errors.New("Лаборатория не найдена")};if e=tx.QueryRow("SELECT name FROM clinics WHERE id=?",in.ClinicID).Scan(&clinic);e!=nil{return Form{},errors.New("Клиника не найдена")}
now:=time.Now().Format(time.RFC3339);out:=Form{Date:now,Owner:in.Owner,Animal:in.Animal,Pet:in.Pet,Age:in.Age,Sex:in.Sex,Breed:in.Breed,Lab:lab,Clinic:clinic,Items:[]FormItem{}};seen:=map[int64]bool{}
for _,sid:=range in.Services{if seen[sid]{continue};seen[sid]=true;var it FormItem;var labID int64;var cp sql.NullInt64;e=tx.QueryRow("SELECT s.name,s.lab_price,s.lab_id,cp.price FROM services s LEFT JOIN clinic_prices cp ON cp.service_id=s.id AND cp.clinic_id=? WHERE s.id=?",in.ClinicID,sid).Scan(&it.Name,&it.LabPrice,&labID,&cp);if e!=nil{return Form{},e};if labID!=in.LabID{return Form{},errors.New("Выбраны исследования другой лаборатории")};if !cp.Valid{return Form{},fmt.Errorf("Не задана цена клиники для «%s»",it.Name)};it.ClinicPrice=cp.Int64;out.LabTotal+=it.LabPrice;out.ClinicTotal+=it.ClinicPrice;out.Items=append(out.Items,it)}
out.CourierPay=out.LabTotal;res,e:=tx.Exec("INSERT INTO forms(lab_id,clinic_id,owner,animal,pet,age,sex,breed,created_at,lab_total,clinic_total) VALUES(?,?,?,?,?,?,?,?,?,?,?)",in.LabID,in.ClinicID,in.Owner,in.Animal,in.Pet,in.Age,in.Sex,in.Breed,now,out.LabTotal,out.ClinicTotal);if e!=nil{return Form{},e};out.ID,_=res.LastInsertId();for _,it:=range out.Items{if _,e=tx.Exec("INSERT INTO form_items(form_id,name,lab_price,clinic_price) VALUES(?,?,?,?)",out.ID,it.Name,it.LabPrice,it.ClinicPrice);e!=nil{return Form{},e}};if e=tx.Commit();e!=nil{return Form{},e};return out,nil}
func(a *App)ListForms()([]Form,error){r,e:=a.db.Query("SELECT f.id,f.created_at,f.owner,f.animal,f.pet,f.age,f.sex,f.breed,l.name,c.name,f.lab_total,f.clinic_total FROM forms f JOIN labs l ON l.id=f.lab_id JOIN clinics c ON c.id=f.clinic_id ORDER BY f.id DESC LIMIT 300");if e!=nil{return nil,e};defer r.Close();o:=[]Form{};for r.Next(){var x Form;if e=r.Scan(&x.ID,&x.Date,&x.Owner,&x.Animal,&x.Pet,&x.Age,&x.Sex,&x.Breed,&x.Lab,&x.Clinic,&x.LabTotal,&x.ClinicTotal);e!=nil{return nil,e};x.CourierPay=x.LabTotal;o=append(o,x)};return o,r.Err()}
func(a *App)GetForm(id int64)(Form,error){var x Form;e:=a.db.QueryRow("SELECT f.id,f.created_at,f.owner,f.animal,f.pet,f.age,f.sex,f.breed,l.name,c.name,f.lab_total,f.clinic_total FROM forms f JOIN labs l ON l.id=f.lab_id JOIN clinics c ON c.id=f.clinic_id WHERE f.id=?",id).Scan(&x.ID,&x.Date,&x.Owner,&x.Animal,&x.Pet,&x.Age,&x.Sex,&x.Breed,&x.Lab,&x.Clinic,&x.LabTotal,&x.ClinicTotal);if e!=nil{return x,e};x.CourierPay=x.LabTotal;r,e:=a.db.Query("SELECT name,lab_price,clinic_price FROM form_items WHERE form_id=? ORDER BY id",id);if e!=nil{return x,e};defer r.Close();x.Items=[]FormItem{};for r.Next(){var it FormItem;if e=r.Scan(&it.Name,&it.LabPrice,&it.ClinicPrice);e!=nil{return x,e};x.Items=append(x.Items,it)};return x,r.Err()}
func (a *App) Dashboard() (map[string]int64, error) {
	o := map[string]int64{}

	for k, t := range map[string]string{
		"labs":    "labs",
		"clinics": "clinics",
		"forms":   "forms",
	} {
		var count int64
		if err := a.db.QueryRow("SELECT COUNT(*) FROM " + t).Scan(&count); err != nil {
			return nil, err
		}
		o[k] = count
	}

	var total int64
	if err := a.db.QueryRow(
		"SELECT COALESCE(SUM(lab_total), 0) FROM forms",
	).Scan(&total); err != nil {
		return nil, err
	}
	o["courierPay"] = total

	return o, nil
}
