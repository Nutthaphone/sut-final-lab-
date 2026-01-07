package Entity
import(
	"testing"
	"github.com/asaskavish/govalidator"
	. "github.com/onsi/gomega"
)
func EmployeeComplete (t *testing.T){
	g := NewWithT(t)
	employee = Employee{
	Name:		"Nutthanun Chansuriya",         
	Salary:		20000,       
	EmployeeCode:	"PR-9120"	 
	}

	Ok,err :=govalidator.validateStruct(Employee)
	g.Expect(ok).To(Betrue())
	g.Expect(err).To(Benil())
}