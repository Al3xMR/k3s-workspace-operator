package v1alpha1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
)

type PlantillaCursoSpec struct {
	CodigoMateria string   `json:"codigoMateria"`
	Paralelo      string   `json:"paralelo"`
	Nivel         int      `json:"nivel"`
	Herramientas  []string `json:"herramientas,omitempty"`
}

type PlantillaCursoStatus struct {
	Fase      string `json:"fase,omitempty"`
	ImagenTag string `json:"imagenTag,omitempty"`
}

type PlantillaCurso struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   PlantillaCursoSpec   `json:"spec,omitempty"`
	Status PlantillaCursoStatus `json:"status,omitempty"`
}

type PlantillaCursoList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []PlantillaCurso `json:"items"`
}

func (in *PlantillaCursoSpec) DeepCopyInto(out *PlantillaCursoSpec) {
	*out = *in
	if in.Herramientas != nil {
		out.Herramientas = make([]string, len(in.Herramientas))
		copy(out.Herramientas, in.Herramientas)
	}
}

func (in *PlantillaCurso) DeepCopyInto(out *PlantillaCurso) {
	*out = *in
	out.TypeMeta = in.TypeMeta
	in.ObjectMeta.DeepCopyInto(&out.ObjectMeta)
	in.Spec.DeepCopyInto(&out.Spec)
	out.Status = in.Status
}

func (in *PlantillaCurso) DeepCopyObject() runtime.Object {
	if in == nil {
		return nil
	}
	out := new(PlantillaCurso)
	in.DeepCopyInto(out)
	return out
}

func (in *PlantillaCursoList) DeepCopyInto(out *PlantillaCursoList) {
	*out = *in
	out.TypeMeta = in.TypeMeta
	in.ListMeta.DeepCopyInto(&out.ListMeta)
	if in.Items != nil {
		out.Items = make([]PlantillaCurso, len(in.Items))
		for i := range in.Items {
			in.Items[i].DeepCopyInto(&out.Items[i])
		}
	}
}

func (in *PlantillaCursoList) DeepCopyObject() runtime.Object {
	if in == nil {
		return nil
	}
	out := new(PlantillaCursoList)
	in.DeepCopyInto(out)
	return out
}