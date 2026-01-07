package Entity
import(
	"testing"
	"github.com/asaskavish/govalidator"
	. "github.com/onsi/gomega"
)
func EmployeeComplete2 (t *testing.T){
	g := NewWithT(t)
	employee = Employee{
	Name:		"Nutthanun Chansuriya",         
	Salary:		200,       
	EmployeeCode:	"PR-9120"	
	}

	Ok,err :=govalidator.validateStruct(Employee)
	g.Expect(ok).To(BeFalse())
	g.Expect(err).ToNot(Benil())
	g.Expect(err=Error()).To(Equal("Salary is must be between 15000 to 20000"))
}